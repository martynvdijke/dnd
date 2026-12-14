package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type QuickRefSection struct {
	Title   string          `json:"title"`
	Icon    string          `json:"icon"`
	Entries []QuickRefEntry `json:"entries"`
}

type QuickRefEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source,omitempty"`
}

type quickRefSectionDef struct {
	key     string
	section QuickRefSection
}

// quickRefSections is the canonical, ordered list of reference sections. The
// list response iterates this slice so clients always receive a deterministic
// order (a Go map would randomise it on every request).
var quickRefSections = []quickRefSectionDef{
	{
		key: "conditions",
		section: QuickRefSection{
			Title: "Conditions",
			Icon:  "fa-face-dizzy",
			Entries: []QuickRefEntry{
				{"Blinded", "A blinded creature can't see and automatically fails ability checks that require sight. Attack rolls against it have advantage, and its attacks have disadvantage.", "PHB p.290"},
				{"Charmed", "A charmed creature can't attack the charmer or target them with harmful abilities. The charmer has advantage on social interactions with it.", "PHB p.290"},
				{"Deafened", "A deafened creature can't hear and automatically fails ability checks that require hearing.", "PHB p.290"},
				{"Exhaustion", "Exhaustion has 6 levels. Level 1: disadvantage on ability checks. Level 2: speed halved. Level 3: disadvantage on attacks and saves. Level 4: HP max halved. Level 5: speed 0. Level 6: death.", "PHB p.291"},
				{"Frightened", "A frightened creature has disadvantage on ability checks and attack rolls while the source is visible. It can't willingly move closer.", "PHB p.290"},
				{"Grappled", "A grappled creature's speed becomes 0. It ends if the grappler is incapacitated or teleports away.", "PHB p.290"},
				{"Incapacitated", "An incapacitated creature can't take actions, bonus actions, or reactions.", "PHB p.290"},
				{"Invisible", "An invisible creature is impossible to see. Attack rolls against it have disadvantage, and its attacks have advantage.", "PHB p.291"},
				{"Paralyzed", "A paralyzed creature is incapacitated, can't move or speak. Attacks that hit are crits if within 5ft. Attack rolls against it have advantage.", "PHB p.291"},
				{"Petrified", "A petrified creature is turned to stone, incapacitated, unaware of surroundings. Resistance to all damage.", "PHB p.291"},
				{"Poisoned", "A poisoned creature has disadvantage on attack rolls and ability checks.", "PHB p.292"},
				{"Prone", "A prone creature's attacks have disadvantage. Attack rolls against it have advantage if within 5ft, disadvantage if beyond.", "PHB p.292"},
				{"Restrained", "A restrained creature's speed is 0. Attacks against it have advantage, and its attacks have disadvantage.", "PHB p.292"},
				{"Stunned", "A stunned creature is incapacitated, can't move. Attacks against it have advantage. It automatically fails STR and DEX saves.", "PHB p.292"},
				{"Unconscious", "An unconscious creature is incapacitated, drops items, and is prone. Attacks that hit are crits if within 5ft.", "PHB p.292"},
			},
		},
	},
	{
		key: "actions",
		section: QuickRefSection{
			Title: "Combat Actions",
			Icon:  "fa-crosshairs",
			Entries: []QuickRefEntry{
				{"Attack", "Make a weapon or unarmed strike.", "PHB p.192"},
				{"Cast a Spell", "Cast a spell with a casting time of 1 action.", "PHB p.192"},
				{"Dash", "Double your speed.", "PHB p.192"},
				{"Disengage", "Your movement doesn't provoke opportunity attacks.", "PHB p.192"},
				{"Dodge", "Until your next turn, attacks against you have disadvantage.", "PHB p.192"},
				{"Help", "Give an ally advantage on an ability check or attack.", "PHB p.192"},
				{"Hide", "Make a Stealth check to hide from enemies.", "PHB p.192"},
				{"Ready", "Prepare an action to take later in the round.", "PHB p.193"},
				{"Search", "Make a Perception or Investigation check.", "PHB p.193"},
				{"Use Object", "Interact with an object or use a special ability.", "PHB p.193"},
			},
		},
	},
	{
		key: "damage-types",
		section: QuickRefSection{
			Title: "Damage Types",
			Icon:  "fa-bolt",
			Entries: []QuickRefEntry{
				{"Acid", "Green, corrosive damage. Common in dragon breath and spells.", ""},
				{"Bludgeoning", "Blunt force from hammers, falls, and explosions.", ""},
				{"Cold", "Freezing damage from ice, frost, and cold environments.", ""},
				{"Fire", "Burning damage from flames, magma, and heat.", ""},
				{"Force", "Pure magical energy. Very few creatures resist it.", ""},
				{"Lightning", "Electrical damage from storms and shock spells.", ""},
				{"Necrotic", "Deathly, decaying energy. Common to undead.", ""},
				{"Piercing", "Sharp point damage from arrows, spears, and stabs.", ""},
				{"Poison", "Toxic damage. Many creatures have resistance or immunity.", ""},
				{"Psychic", "Mental damage that bypasses physical defenses.", ""},
				{"Radiant", "Holy, searing light. Effective against undead.", ""},
				{"Slashing", "Cutting damage from swords, claws, and blades.", ""},
				{"Thunder", "Sonic damage from loud, concussive force.", ""},
			},
		},
	},
	{
		key: "skills",
		section: QuickRefSection{
			Title: "Skills",
			Icon:  "fa-star",
			Entries: []QuickRefEntry{
				{"Acrobatics (DEX)", "Stay on your feet, perform flips, navigate narrow surfaces.", "PHB p.176"},
				{"Animal Handling (WIS)", "Calm or train animals, ride mounts.", "PHB p.178"},
				{"Arcana (INT)", "Recall lore about spells, magic items, and planes.", "PHB p.177"},
				{"Athletics (STR)", "Climb, swim, jump, grapple, shove.", "PHB p.175"},
				{"Deception (CHA)", "Lie convincingly, disguise intent.", "PHB p.178"},
				{"History (INT)", "Recall lore about kingdoms, wars, and past events.", "PHB p.177"},
				{"Insight (WIS)", "Read intentions, detect lies, gauge mood.", "PHB p.178"},
				{"Intimidation (CHA)", "Coerce, threaten, browbeat.", "PHB p.179"},
				{"Investigation (INT)", "Search for clues, deduce patterns, find hidden objects.", "PHB p.178"},
				{"Medicine (WIS)", "Stabilize dying, diagnose illness.", "PHB p.178"},
				{"Nature (INT)", "Recall lore about terrain, plants, animals, weather.", "PHB p.178"},
				{"Perception (WIS)", "Notice hidden creatures, hear sounds, spot details.", "PHB p.178"},
				{"Performance (CHA)", "Entertain, sing, dance, act.", "PHB p.179"},
				{"Persuasion (CHA)", "Convince, negotiate, charm.", "PHB p.179"},
				{"Religion (INT)", "Recall lore about gods, rituals, undead.", "PHB p.178"},
				{"Sleight of Hand (DEX)", "Pick pockets, palm objects, perform tricks.", "PHB p.177"},
				{"Stealth (DEX)", "Move silently, hide, avoid notice.", "PHB p.177"},
				{"Survival (WIS)", "Track, hunt, navigate, avoid natural hazards.", "PHB p.178"},
			},
		},
	},
	{
		key: "cover",
		section: QuickRefSection{
			Title: "Cover",
			Icon:  "fa-shield",
			Entries: []QuickRefEntry{
				{"Half Cover", "+2 bonus to AC and Dexterity saving throws. Granted by low walls, furniture, or creatures (at least half the target is blocked).", "PHB p.196"},
				{"Three-Quarters Cover", "+5 bonus to AC and Dexterity saving throws. Granted by thick walls, large boulders, or arrow slits (about three-quarters blocked).", "PHB p.196"},
				{"Total Cover", "A target with total cover can't be targeted directly by an attack or a spell, though some area effects can still reach it.", "PHB p.196"},
				{"Cover in Melee", "If a target is behind another creature, the attacker chooses which one provides cover; a creature can provide half cover only.", "PHB p.196"},
				{"Cover and Area Effects", "Cover does not protect against area effects unless a spell or effect says otherwise.", "PHB p.196"},
			},
		},
	},
	{
		key: "vision-light",
		section: QuickRefSection{
			Title: "Vision & Light",
			Icon:  "fa-eye",
			Entries: []QuickRefEntry{
				{"Bright Light", "Normal vision. Lets most creatures see normally; broad daylight, torches, and similar sources.", "PHB p.183"},
				{"Dim Light", "Lightly obscured. Shadows and twilight create a lightly obscured area.", "PHB p.183"},
				{"Lightly Obscured", "Creatures have disadvantage on Wisdom (Perception) checks that rely on sight.", "PHB p.183"},
				{"Heavily Obscured", "Darkness, opaque fog, or dense foliage blocks vision entirely; a creature is effectively blinded when trying to see something there.", "PHB p.183"},
				{"Darkvision", "See in darkness as if it were dim light within the given range (usually 60 ft), and in dim light as if it were bright light. Can't discern colour in darkness, only shades of grey.", "PHB p.183"},
				{"Blindsight", "Perceive surroundings without relying on sight, within the given range (often 60 ft), even while blinded or in darkness.", "PHB p.183"},
				{"Truesight", "See in normal and magical darkness, see invisible creatures and objects, automatically detect visual illusions and see their true form, and perceive the Ethereal Plane, within the given range.", "PHB p.183"},
				{"Passive Perception", "10 + Wisdom (Perception) modifier (plus any relevant proficiency). Used as the DC for another creature's Stealth check.", "PHB p.175"},
			},
		},
	},
	{
		key: "travel",
		section: QuickRefSection{
			Title: "Travel",
			Icon:  "fa-map-signs",
			Entries: []QuickRefEntry{
				{"Fast Pace", "400 miles per day, 4 miles per hour. Takes a -5 penalty to passive Perception (Wisdom) scores.", "PHB p.182"},
				{"Normal Pace", "300 miles per day, 3 miles per hour.", "PHB p.182"},
				{"Slow Pace", "200 miles per day, 2 miles per hour. Can move stealthily at a normal pace.", "PHB p.182"},
				{"Forced March", "Travel beyond 8 hours per day: each extra hour requires a DC 10 Constitution saving throw or gain 1 level of exhaustion.", "PHB p.181"},
				{"Difficult Terrain", "Every foot of movement in difficult terrain costs 2 feet of speed. Terrain such as dense forest, deep mud, or steep stairs.", "PHB p.182"},
				{"Climbing & Swimming", "Each foot of movement costs 1 extra foot (2 feet total) unless the creature has a climbing or swimming speed.", "PHB p.182"},
				{"Jumping", "Running long jump: STR score in feet after a 10 ft run-up. Running high jump: 3 + STR modifier feet. Standing jumps are half without a run-up.", "PHB p.182"},
				{"Carrying Capacity", "You can carry STR × 15 pounds. Pushing, dragging, or lifting allows up to STR × 30 pounds (speed 5 ft).", "PHB p.176"},
			},
		},
	},
	{
		key: "resting",
		section: QuickRefSection{
			Title: "Resting & Downtime",
			Icon:  "fa-bed",
			Entries: []QuickRefEntry{
				{"Short Rest", "At least 1 hour of light activity (eating, reading, tending wounds). During it a creature can spend one or more Hit Dice to regain hit points.", "PHB p.186"},
				{"Long Rest", "At least 8 hours, at least 6 of which are sleep. Regain all hit points and up to half your maximum Hit Dice. A creature can't benefit from more than one long rest per 24 hours.", "PHB p.186"},
				{"Hit Dice", "Spend a Hit Die during a short rest to regain that die + Constitution modifier hit points. Regain half your maximum (minimum 1) after a long rest.", "PHB p.186"},
				{"Downtime", "Days between adventures can be spent crafting items, training proficiencies, researching, or recuperating from a lingering injury.", "PHB p.187"},
				{"Death Saves", "At 0 HP on your turn, roll d20: 10+ succeeds. Three successes stabilize you; three failures kill you. A natural 20 counts as 2 successes, a natural 1 as 2 failures. Damage at 0 HP is a failure (a crit is 2).", "PHB p.197"},
				{"Stabilizing a Creature", "A creature at 0 HP that isn't killed is unconscious and makes death saves; another creature can use an action to stabilize it with a DC 10 Wisdom (Medicine) check (stops death saves, stays unconscious).", "PHB p.197"},
			},
		},
	},
	{
		key: "ability-checks",
		section: QuickRefSection{
			Title: "Ability Checks",
			Icon:  "fa-dice-d20",
			Entries: []QuickRefEntry{
				{"Ability Check", "Roll d20 + ability modifier. Add proficiency bonus if proficient in the relevant skill or tool. Compare total to the DC.", "PHB p.174"},
				{"Advantage", "Roll two d20 and use the higher result. Multiple sources of advantage don't stack.", "PHB p.173"},
				{"Disadvantage", "Roll two d20 and use the lower result. Advantage and disadvantage cancel out regardless of how many sources of each apply.", "PHB p.173"},
				{"Common DCs", "Very Easy 5, Easy 10, Medium 15, Hard 20, Very Hard 25, Nearly Impossible 30.", "PHB p.174"},
				{"Contest", "When two creatures both try to act directly against each other, both make the relevant ability check; the higher total wins (ties go to the defender).", "PHB p.174"},
				{"Passive Check", "10 + all modifiers normally applied to a check (ability modifier, proficiency if any). Used for repeated or hidden checks such as passive Perception.", "PHB p.175"},
				{"Working Together", "A helper can grant advantage on an ability check if they can reasonably aid; the helper can't take another action if they do.", "PHB p.175"},
				{"Group Check", "The group succeeds if at least half its members succeed on the check.", "PHB p.175"},
				{"Proficiency Bonus", "+2 at level 1 and increases with level. Added to ability checks, attack rolls, and saving throws when proficient.", "PHB p.173"},
			},
		},
	},
	{
		key: "combat-options",
		section: QuickRefSection{
			Title: "Combat Options",
			Icon:  "fa-swords",
			Entries: []QuickRefEntry{
				{"Opportunity Attack", "Use your reaction to make one melee attack against a creature you can see that leaves your reach. Avoided by Disengage or teleport.", "PHB p.195"},
				{"Grapple", "Special melee attack using an Attack action. Athletics check vs target's Athletics or Acrobatics. Target must be no more than one size larger. Success reduces target's speed to 0.", "PHB p.195"},
				{"Shove", "Special melee attack: Athletics check vs target's Athletics or Acrobatics. Target no more than one size larger. Success pushes 5 ft or knocks prone.", "PHB p.195"},
				{"Two-Weapon Fighting", "When you attack with a light melee weapon, use a bonus action to attack with a different light melee weapon in your other hand. Don't add ability modifier to the off-hand damage unless negative.", "PHB p.195"},
				{"Mounted Combat", "A controlled mount acts on your turn and can only Dash, Disengage, or Dodge; an independent mount acts on its own initiative. You can make melee attacks against creatures within 5 ft of the mount.", "PHB p.198"},
				{"Spellcasting in Melee", "Ranged spell attacks have disadvantage when a hostile creature within 5 ft can see you and isn't incapacitated.", "PHB p.195"},
				{"Moving Around Creatures", "Move through an ally's space (not ending there) freely. Move through a hostile's space only if it is at least two sizes larger or smaller, and the space is difficult terrain.", "PHB p.191"},
				{"Bonus Actions", "You can take at most one bonus action on your turn; you choose when to take it, and only if a feature, spell, or trait grants one.", "PHB p.189"},
				{"Reactions", "You can take at most one reaction per round, which resets at the start of your turn. Reactions interrupt the current turn.", "PHB p.190"},
			},
		},
	},
}

var quickRefIndex = func() map[string]QuickRefSection {
	m := make(map[string]QuickRefSection, len(quickRefSections))
	for _, def := range quickRefSections {
		m[def.key] = def.section
	}
	return m
}()

// filterQuickRefEntries returns entries whose name or description contains
// query (case-insensitive). An empty query returns the entries unchanged.
func filterQuickRefEntries(entries []QuickRefEntry, query string) []QuickRefEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return entries
	}
	out := make([]QuickRefEntry, 0, len(entries))
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Name), q) || strings.Contains(strings.ToLower(e.Description), q) {
			out = append(out, e)
		}
	}
	return out
}

func filterQuickRefSection(sec QuickRefSection, query string) QuickRefSection {
	filtered := filterQuickRefEntries(sec.Entries, query)
	if filtered == nil {
		filtered = []QuickRefEntry{}
	}
	sec.Entries = filtered
	return sec
}

func GetQuickReference(c *gin.Context) {
	section := strings.TrimSpace(c.Query("section"))
	q := c.Query("q")

	if section != "" {
		sec, ok := quickRefIndex[section]
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "section not found"})
			return
		}
		c.JSON(http.StatusOK, filterQuickRefSection(sec, q))
		return
	}

	result := make([]QuickRefSection, 0, len(quickRefSections))
	for _, def := range quickRefSections {
		sec := filterQuickRefSection(def.section, q)
		// With a search query, omit sections that have no matching entries.
		if strings.TrimSpace(q) != "" && len(sec.Entries) == 0 {
			continue
		}
		result = append(result, sec)
	}
	c.JSON(http.StatusOK, result)
}
