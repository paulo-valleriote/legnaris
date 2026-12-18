import { useRef, useState, type ComponentType } from 'react';
import type { Sheet } from '../api/models/sheet';
import type { MessageKey } from '../l10n/strings';
import { message } from '../l10n/strings';
import { downloadJson } from '../sheet/export_file';
import { usePresetContext } from '../sheet/preset/preset_context';
import { HelpPanel, HelpToggle } from '../sheet/sheet_help';
import { RollModeMenuItems } from '../sheet/preset/roll_mode_menu';
import { SheetMoreMenu } from '../sheet/sheet_more_menu';
import { demoExportBody, demoExportFileName } from './demo_export';

interface DemoSheetToolsProps {
  readonly sheet: Sheet;
  readonly helpBoxed?: MessageKey;
  readonly rollMenu?: boolean;
  readonly Toolbar?: ComponentType;
  readonly editing: boolean;
  readonly onToggleEditing: () => void;
}

export function DemoSheetTools({
  sheet,
  helpBoxed,
  rollMenu = false,
  Toolbar,
  editing,
  onToggleEditing,
}: DemoSheetToolsProps) {
  const { store } = usePresetContext();
  const [helpOpen, setHelpOpen] = useState(false);
  const helpRef = useRef<HTMLButtonElement>(null);

  const exportJson = () => {
    const body = demoExportBody(sheet, store.getState().data, new Date());
    downloadJson(demoExportFileName(sheet.name), body);
  };

  return (
    <>
      <div className="lg-demo-sheet__tools">
        {Toolbar === undefined ? null : (
          <div className="lg-demo-sheet__tools-start">
            <Toolbar />
          </div>
        )}
        <div className="lg-demo-sheet__tools-end">
          <button
            id="sheet-edit-toggle"
            type="button"
            className="lg-button lg-button--outline lg-button--sm"
            aria-pressed={editing}
            onClick={onToggleEditing}
          >
            {message(editing ? 'sheet.editDone' : 'sheet.edit')}
          </button>
          <HelpToggle
            open={helpOpen}
            buttonRef={helpRef}
            onToggle={() => setHelpOpen((open) => !open)}
          />
          <SheetMoreMenu
            busy={false}
            extraItems={rollMenu ? <RollModeMenuItems /> : undefined}
            actions={[
              {
                id: 'export',
                label: message('sheet.export'),
                disabled: false,
                onSelect: exportJson,
              },
            ]}
          />
        </div>
      </div>
      {helpOpen && (
        <HelpPanel
          boxed
          boxedCopy={helpBoxed}
          onDismiss={() => {
            setHelpOpen(false);
            helpRef.current?.focus();
          }}
        />
      )}
    </>
  );
}
