package generation

const toolsGuidance = `Tools are available for this job. Before you choose a spell, subclass or feat, call lookup_catalog to check its name and minimum level. Before you reply, call validate_draft with your complete draft and fix every reported violation. Reply with the JSON object only after the tools have answered; never put a tool call inside the JSON.`

const toolsVersionMarker = "+tools=1"
