const CLASSES = {
  Barbarian:["barbarian","barbaro","barbara","barbare","barbar"],
  Bard:["bard","bardo","barda","barde"],
  Cleric:["cleric","clerigo","cleriga","clerc"],
  Druid:["druid","druida","druide"],
  Fighter:["fighter","guerreiro","guerreira","guerrero","kampfer","guerrier"],
  Monk:["monk","monge","monja","monje","moine"],
  Paladin:["paladin","paladino","paladina"],
  Ranger:["ranger","patrulheiro","patrulheira","guardiao","guardia","explorador"],
  Rogue:["rogue","ladino","ladina","picaro","roublard"],
  Sorcerer:["sorcerer","sorceress","feiticeiro","feiticeira","hechicero"],
  Warlock:["warlock","bruxo","bruxa","brujo"],
  Wizard:["wizard","wizardry","mago","maga","magicien"]
};
const CLASS_HINTS = {
  Barbarian:["viking","raider","berserker","selvagem"],
  Bard:["entertainer","minstrel","menestrel","lute","alaude"],
  Cleric:["priest","sacerdote","sacerdotisa","temple","templo","acolyte"],
  Druid:["grove","hermit","bosque sagrado","eremita"],
  Fighter:["soldier","samurai","soldado","mercenary","mercenario","gladiador","knight","cavaleiro"],
  Monk:["dojo","monastery","mosteiro","unarmed","desarmado"],
  Paladin:["oath","juramento"],
  Ranger:["tracker","nomad","rastreador","cacador","cacadora","nomade","hunter"],
  Rogue:["thief","smuggler","pirate","ladrao","ladra","pirata","assassin","assassino","netrunner"],
  Sorcerer:["draconic","sorcerous"],
  Warlock:["pact","pacto","fiend"],
  Wizard:["archmage","arcanista","spellbook","grimorio","inventor","inventora"]
};
const SPECIES = {
  Dragonborn:["dragonborn","draconato","draconata"],
  Dwarf:["dwarf","dwarven","anao","ana","enano","nain"],
  Elf:["elf","elven","elfo","elfa","elfico","elfica"],
  Gnome:["gnome","gnomo","gnoma"],
  Goliath:["goliath","golias"],
  Halfling:["halfling","pequenino","pequenina","mediano"],
  Human:["human","humano","humana","menschlicher"],
  Orc:["orc","orco","orque"],
  Tiefling:["tiefling","tiferino","tiferina"]
};
const BACKGROUNDS = {
  Acolyte:["acolyte","acolito","acolita"],
  Criminal:["criminal","criminoso","criminosa","smuggling","contrabandista"],
  Sage:["sage","sabio","sabia","estudioso","estudiosa"],
  Soldier:["soldier","soldado","veterano","veterana"]
};
const SUBCLASS = {Barbarian:["Path of the Berserker"],Bard:["College of Lore"],Cleric:["Life Domain"],Druid:["Circle of the Land"],Fighter:["Champion"],Monk:["Warrior of the Open Hand"],Paladin:["Oath of Devotion"],Ranger:["Hunter"],Rogue:["Thief"],Sorcerer:["Draconic Sorcery"],Warlock:["Fiend Patron"],Wizard:["Evoker"]};
const NEGATORS = ["not","never","no","nao","nunca","hates","odeia","refuses","recusa"];

const fold = s => s.normalize("NFD").replace(/\p{M}/gu,"").toLowerCase();

function mentions(text, lexicon) {
  const out = [];
  for (const [name, words] of Object.entries(lexicon))
    for (const w of words) {
      const re = new RegExp("(?<![\\p{L}])" + w + "(?:es|s)?(?![\\p{L}])", "gu");
      for (const m of text.matchAll(re)) {
        const before = text.slice(0, m.index).split(/[.,;!?]/).pop().trim().split(/\s+/).slice(-3);
        out.push({name, word: m[0], at: m.index, negated: before.some(b => NEGATORS.includes(b))});
      }
    }
  return out.sort((a,b)=>a.at-b.at);
}

function readLevel(text) {
  const m = text.match(/(?:level|lvl|nivel|niveau|nv\.?)\s*(\d{1,2})(?!\d)/) || text.match(/(?<!\d)(\d{1,2})\s*[oº]?\s*(?:-level|th-level| de nivel| nivel)/);
  if (!m) return null;
  return Math.min(20, Math.max(1, Number(m[1])));
}

function pickMention(raw, found, text, policy) {
  const usable = found.filter(f => !f.negated);
  const names = [...new Set(usable.map(f=>f.name))];
  if (names.length < 2) return {value: names[0] || null, word: usable[0]?.word, conflict:false};
  const dom = text.search(/dominant|principal/);
  let chosen = usable[0];
  if (policy === "dominant" && dom >= 0) chosen = usable.reduce((a,b)=>Math.abs(b.at-dom)<Math.abs(a.at-dom)?b:a);
  if (policy === "last") chosen = usable[usable.length-1];
  if (policy === "draw") return {value:null, conflict:true, among:names};
  return {value: chosen.name, word: chosen.word, conflict:true, among:names};
}

function rng(seed) { let a = seed >>> 0; return () => { a += 0x6D2B79F5; let t = a; t = Math.imul(t ^ t >>> 15, t | 1); t ^= t + Math.imul(t ^ t >>> 7, t | 61); return ((t ^ t >>> 14) >>> 0) / 4294967296; }; }
const draw = (list, r) => list[Math.floor(r()*list.length)];

function select(concept, opts, seed) {
  const text = fold(concept), r = rng(seed);
  const field = (lex, hints, among) => {
    const p = pickMention(concept, mentions(text, lex), text, opts.conflict);
    if (p.value) return {value:p.value, source:"lido", why:p.word, conflict:p.conflict, among:p.among};
    if (hints && opts.hints) {
      const h = mentions(text, hints).filter(x=>!x.negated);
      if (h.length) return {value:h[0].name, source:"pista", why:h[0].word};
    }
    const pool = p.among || among || Object.keys(lex);
    if (opts.unknown === "model" && !p.among) return {value:null, source:"modelo", among:pool};
    return {value: draw(pool, r), source:"sorteado", among: p.among};
  };
  const cls = field(CLASSES, CLASS_HINTS);
  const species = field(SPECIES);
  const background = field(BACKGROUNDS);
  const lv = readLevel(text);
  const level = lv ? {value:lv, source:"lido"} : {value:1, source:"padrão"};
  const subclass = level.value < 3 ? {value:"—", source:"nível < 3"} : cls.value ? {value:draw(SUBCLASS[cls.value], r), source:"determinado"} : {value:null, source:"modelo"};
  return {class:cls, species, background, level, subclass};
}
