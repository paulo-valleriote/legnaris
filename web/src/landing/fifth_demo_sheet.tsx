import { useState, type ReactNode } from 'react';
import { message } from '../l10n/strings';
import { PendingCardOverrideProvider } from '../sheet/preset/pending_card';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fifthDemoCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { PresetPlayView } from '../sheet/preset/play_view';
import { usePresetTabs } from '../sheet/sheet_view';
import { DemoProvider } from './demo_provider';
import { DemoSheetTools } from './demo_sheet_tools';
import { FIFTH_DEMO_SHEET, FIFTH_DEMO_SHEET_ID, FIFTH_DEMO_TEMPLATE } from './fifth_demo_character';
import { templateDerivation } from './template_derivation';
import './demo_page.css';

const fifthCharacterPreset = presetFromConfig(fifthDemoCharacterConfig);

const fifthCharacterDerivation = templateDerivation(FIFTH_DEMO_TEMPLATE);

const FIFTH_DEMO_TAB_IDS = (fifthCharacterPreset.tabs ?? []).map((tab) => tab.id);

interface FifthDemoSheetProps {
  readonly onInteract?: () => void;
  readonly pendingAction?: ReactNode;
}

export default function FifthDemoSheet({ onInteract, pendingAction }: FifthDemoSheetProps) {
  const [editing, setEditing] = useState(false);
  const tabs = usePresetTabs({
    sheetId: FIFTH_DEMO_SHEET_ID,
    tabIds: FIFTH_DEMO_TAB_IDS,
    persist: false,
  });
  const sheet = (
    <DemoProvider
      template={FIFTH_DEMO_TEMPLATE}
      sheet={FIFTH_DEMO_SHEET}
      derive={fifthCharacterDerivation}
      onInteract={onInteract}
      editing={editing}
    >
      <div className="lg-demo-sheet" data-testid="landing-fifth-demo-sheet">
        <fifthCharacterPreset.Header level={2} />
        <DemoSheetTools
          sheet={FIFTH_DEMO_SHEET}
          helpBoxed={fifthCharacterPreset.helpBoxed}
          rollMenu={fifthCharacterPreset.hasRollMode === true}
          Toolbar={fifthCharacterPreset.Toolbar}
          editing={editing}
          onToggleEditing={() => setEditing((current) => !current)}
        />
        <PresetPlayView
          preset={fifthCharacterPreset}
          activeTab={tabs.activeTab}
          onSelectTab={tabs.selectTab}
        />
        <p className="lg-demo__lead" data-testid="landing-fifth-demo-note">
          {message('landing.fifthDemoNote')}
        </p>
      </div>
    </DemoProvider>
  );
  if (pendingAction === undefined) {
    return sheet;
  }
  return (
    <PendingCardOverrideProvider
      value={{ note: message('demo.pendingNote'), action: pendingAction }}
    >
      {sheet}
    </PendingCardOverrideProvider>
  );
}
