import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import { failureCopy } from '../api/error_mapper';
import type { SheetKind } from '../api/models/plan';
import type { Sheet } from '../api/models/sheet';
import { valueAtPath } from '../api/models/sheet';
import type { FieldNode, TemplateDetail } from '../api/models/template';
import { useApiClient } from '../app/providers';
import { TemplateName } from '../catalog/template_name';
import { buildSections } from '../engine/field_grouping';
import { setPathValue } from '../engine/sheet_defaults';
import { SheetForm } from '../engine/sheet_form';
import type { RecordListActions } from '../engine/sheet_form';
import { generationCopy, message } from '../l10n/strings';
import { diceValueFor } from '../sheet/read_only_sheet';
import { presetFor } from '../sheet/preset/registry';
import { PresetPlayView } from '../sheet/preset/play_view';
import { PresetProvider } from '../sheet/preset/preset_context';
import { editableLeafPaths } from '../sheet/sheet_edit';
import { usePresetTabs } from '../sheet/sheet_view';
import { SECTION_TAB_PREFIX, SectionPanels } from '../sheet/section_index';
import { DiceProvider } from '../sheet/dice_row';
import { Button } from '../ui/button';
import { Dialog } from '../ui/dialog';
import { Field } from '../ui/field';
import { TabBar } from '../ui/tab_bar';
import { createReviewStore } from './review_store';
import type { ReviewStore } from './review_store';
import './generate.css';

const NAME_PATH = 'identity.name';

export interface ReviewPreview {
  readonly generationId: string;
  readonly sheetKind: SheetKind;
  readonly values: Record<string, unknown>;
  readonly suggestedName: string;
}

export interface ReviewSaveInput {
  readonly sheetName: string;
  readonly values: Record<string, unknown>;
}

export interface ReviewSheetProps {
  readonly template: TemplateDetail;
  readonly preview: ReviewPreview;
  readonly onDirtyChange: (dirty: boolean) => void;
  readonly onRegenerate: () => void;
  readonly onSave: (input: ReviewSaveInput) => Promise<void>;
}

function nameIn(data: Record<string, unknown>): string {
  const raw = valueAtPath(data, NAME_PATH);
  return typeof raw === 'string' ? raw.trim() : '';
}

function hasNameField(template: TemplateDetail): boolean {
  return editableLeafPaths(template.fields).has(NAME_PATH);
}

function seedValues(template: TemplateDetail, preview: ReviewPreview): Record<string, unknown> {
  const values = structuredClone(preview.values);
  const suggested = preview.suggestedName.trim();
  if (hasNameField(template) && nameIn(values) === '' && suggested !== '') {
    setPathValue(values, NAME_PATH, suggested);
  }
  return values;
}

function fallbackName(template: TemplateDetail, preview: ReviewPreview): string {
  if (hasNameField(template)) {
    return '';
  }
  return nameIn(preview.values) || preview.suggestedName.trim();
}

function focusNameInput(root: HTMLElement, label: string): void {
  const match = Array.from(root.querySelectorAll('input')).find(
    (input) => input.labels?.[0]?.textContent?.trim() === label,
  );
  match?.focus();
}

export function ReviewSheet({
  template,
  preview,
  onDirtyChange,
  onRegenerate,
  onSave,
}: ReviewSheetProps) {
  const client = useApiClient();
  const [store] = useState<ReviewStore>(() =>
    createReviewStore({ template, values: seedValues(template, preview) }, { client }),
  );
  useEffect(() => () => store.dispose(), [store]);

  const edits = useSyncExternalStore(store.subscribe, store.getState);
  const previewFailed = useSyncExternalStore(store.subscribePreview, store.previewFailed);
  const named = hasNameField(template);
  const [sheetName, setSheetName] = useState(() => fallbackName(template, preview));
  const [nameMissing, setNameMissing] = useState(false);
  const [focusRequest, setFocusRequest] = useState(0);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | undefined>(undefined);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const rootRef = useRef<HTMLElement>(null);
  const barRef = useRef<HTMLDivElement>(null);

  const hasEdits = edits.editedPaths.size > 0;
  useEffect(() => {
    onDirtyChange(hasEdits);
  }, [hasEdits, onDirtyChange]);

  const trimmedName = named ? nameIn(edits.data) : sheetName.trim();
  const preset = useMemo(() => presetFor(template), [template]);
  const sections = useMemo(() => buildSections(template.fields), [template.fields]);
  const nameSection = useMemo(
    () => sections.find((section) => section.leaves.some((leaf) => leaf.path === NAME_PATH)),
    [sections],
  );
  const tabIds = useMemo(
    () =>
      preset === undefined
        ? sections.map((section) => section.key)
        : (preset.tabs?.map((tab) => tab.id) ?? []),
    [preset, sections],
  );
  const tabs = usePresetTabs({ sheetId: '', tabIds, persist: false });
  const dice = useMemo(() => diceValueFor(template, store), [template, store]);
  const sheet = useMemo<Sheet>(
    () => ({
      id: '',
      templateId: template.id,
      kind: preview.sheetKind,
      name: trimmedName,
      data: preview.values,
      createdAt: '',
      updatedAt: '',
    }),
    [template.id, preview.sheetKind, preview.values, trimmedName],
  );
  const recordActions = useMemo<RecordListActions>(
    () => ({
      add: (listPath) => store.addRecord(listPath),
      remove: (listPath, recordID) => store.removeRecord(listPath, recordID),
      move: (listPath, recordID, direction) => {
        store.moveRecord(listPath, recordID, direction);
      },
    }),
    [store],
  );

  useEffect(() => {
    const bar = barRef.current;
    const root = rootRef.current;
    if (bar === null || root === null || typeof ResizeObserver === 'undefined') {
      return undefined;
    }
    const apply = () =>
      root.style.setProperty('--lg-review-bar-height', `${bar.getBoundingClientRect().height}px`);
    apply();
    const observer = new ResizeObserver(apply);
    observer.observe(bar);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const root = rootRef.current;
    if (focusRequest === 0 || root === null) {
      return;
    }
    if (named && preset !== undefined) {
      root.querySelector<HTMLButtonElement>('[data-testid="sheet-name"] button')?.click();
    } else if (named) {
      focusNameInput(root, message('sheet.nameLabel'));
    } else {
      root.querySelector<HTMLInputElement>('#generate-sheet-name')?.focus();
    }
  }, [focusRequest, named, preset]);

  const nameLabel = message('sheet.nameLabel');
  const invalid: string | undefined = edits.invalidPaths.values().next().value;
  const barError = invalid ?? saveError;

  function requestNameFocus() {
    const tabId = preset === undefined ? nameSection?.key : preset.defaultTab;
    if (tabId !== undefined) {
      tabs.selectTab(tabId);
    }
    setFocusRequest((count) => count + 1);
  }

  async function save() {
    if (saving) {
      return;
    }
    if (trimmedName === '') {
      setNameMissing(true);
      requestNameFocus();
      return;
    }
    setNameMissing(false);
    if (invalid !== undefined) {
      setSaveError(undefined);
      return;
    }
    setSaving(true);
    setSaveError(undefined);
    try {
      await onSave({ sheetName: trimmedName, values: store.getState().data });
    } catch (error: unknown) {
      setSaving(false);
      setSaveError(failureCopy(error));
    }
  }

  function regenerate() {
    if (hasEdits) {
      setConfirmOpen(true);
      return;
    }
    onRegenerate();
  }

  const title = generationCopy('generate.previewTitle', preview.sheetKind);
  const showNameMissing = nameMissing && trimmedName === '';
  const activeTab = tabs.activeTab;

  return (
    <section
      ref={rootRef}
      className="lg-review"
      aria-label={title}
      aria-describedby="generate-review-note"
    >
      <div className="lg-review__bar" ref={barRef}>
        <div className="lg-review__heading">
          <h2 className="lg-review__title">{title}</h2>
          <p className="lg-review__status">{message('generate.reviewStatus')}</p>
        </div>
        <div className="lg-review__actions">
          <Button variant="secondary" label={message('generate.regenerate')} onClick={regenerate} />
          <Button
            variant="primary"
            label={saving ? message('generate.accepting') : message('generate.accept')}
            loading={saving}
            disabled={saving}
            onClick={() => void save()}
          />
        </div>
        {showNameMissing ? (
          <p role="alert" className="lg-review__alert">
            {message('generate.sheetNameRequired')}
          </p>
        ) : null}
        {barError !== undefined && !showNameMissing ? (
          <p role="alert" className="lg-review__alert">
            {barError}
          </p>
        ) : null}
      </div>
      {template.gameSystem !== undefined && (
        <p className="lg-generate__template">
          <TemplateName name={template.name} notice={template.gameSystem.notice} />
        </p>
      )}
      <p id="generate-review-note" className="lg-generate__review-note">
        {generationCopy('generate.previewNote', preview.sheetKind)}
      </p>
      {named ? null : (
        <Field
          label={nameLabel}
          id="generate-sheet-name"
          value={sheetName}
          required
          error={showNameMissing ? message('generate.sheetNameRequired') : undefined}
          onChange={setSheetName}
        />
      )}
      {previewFailed ? (
        <p role="status" className="lg-generate__note">
          {message('generate.previewFailed')}
        </p>
      ) : null}
      {preset === undefined ? (
        <GenericTabs
          sections={sections}
          fields={template.fields}
          activeTab={activeTab}
          onSelectTab={tabs.selectTab}
          data={edits.data}
          store={store}
          recordActions={recordActions}
        />
      ) : (
        <PresetProvider store={store} template={template} sheet={sheet} dice={dice} editing review>
          <DiceProvider value={dice}>
            <PresetPlayView preset={preset} activeTab={activeTab} onSelectTab={tabs.selectTab} />
          </DiceProvider>
        </PresetProvider>
      )}
      <Dialog
        open={confirmOpen}
        title={message('generate.discardTitle')}
        description={message('generate.discardBody')}
        onClose={() => setConfirmOpen(false)}
        actions={
          <>
            <Button
              variant="primary"
              label={message('sheet.cancel')}
              onClick={() => setConfirmOpen(false)}
            />
            <Button
              variant="danger"
              label={message('generate.regenerate')}
              onClick={() => {
                setConfirmOpen(false);
                onRegenerate();
              }}
            />
          </>
        }
      />
    </section>
  );
}

function GenericTabs({
  sections,
  fields,
  activeTab,
  onSelectTab,
  data,
  store,
  recordActions,
}: {
  readonly sections: ReturnType<typeof buildSections>;
  readonly fields: Readonly<Record<string, FieldNode>>;
  readonly activeTab: string | undefined;
  readonly onSelectTab: (id: string) => void;
  readonly data: Record<string, unknown>;
  readonly store: ReviewStore;
  readonly recordActions: RecordListActions;
}) {
  const links = sections.map((section) => ({ key: section.key, label: section.label }));
  const current = links.find((link) => link.key === activeTab)?.key ?? links[0]?.key;
  const shown: Record<string, FieldNode> = Object.fromEntries(
    Object.entries(fields).filter(([key]) => key === current),
  );
  return (
    <div className="lg-sheet lg-sheet--readonly" data-testid="review-generic">
      {links.length > 1 && current !== undefined ? (
        <div className="lg-sectionbar">
          <div className="lg-sectionbar__inner">
            <TabBar
              label={message('sheet.sections')}
              tabs={links.map((link) => ({ id: link.key, label: link.label, count: 0 }))}
              activeId={current}
              idPrefix={SECTION_TAB_PREFIX}
              onSelect={onSelectTab}
              className="lg-sectionbar__tabs"
            />
          </div>
        </div>
      ) : null}
      <SectionPanels enabled links={links} activeKey={current}>
        <SheetForm
          fields={shown}
          data={data}
          onChanged={(path, value) => store.setPath(path, value)}
          recordActions={recordActions}
        />
      </SectionPanels>
    </div>
  );
}
