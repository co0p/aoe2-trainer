// xsdata.xs writes one game-state snapshot per second to <scenario>.xsdat.
//
// Install this file in resources\_common\xs and load it from a custom scenario
// (Script Call) or a random map (#includeXS). Use it in single-player only: it
// calls xsUnsyncGetLocalPlayerId and writes a file for the local player.
//
// Each snapshot is 16 little-endian signed 32-bit integers:
//
//	magic, version, sequence, gameTime,
//	wood, food, gold, stone,
//	woodVillagers, foodVillagers, goldVillagers, stoneVillagers,
//	totalVillagers, idleVillagers, age, check
//
// check is the sum of fields 2 through 14. It is written last so a partial
// write is rejected by internal/adapters/xsdata.

const int XSD_MAGIC = 481851953;
const int XSD_VERSION = 1;

// Player resource IDs.
const int XSD_FOOD = 0;
const int XSD_WOOD = 1;
const int XSD_STONE = 2;
const int XSD_GOLD = 3;
const int XSD_CURRENT_AGE = 6;

// Object classes. Class IDs are offset by 900 in the game data.
const int XSD_VILLAGER_CLASS = 904;
const int XSD_SEA_FISH_CLASS = 905;
const int XSD_FORAGE_BUSH_CLASS = 907;
const int XSD_STONE_MINE_CLASS = 908;
const int XSD_PREY_ANIMAL_CLASS = 909;
const int XSD_TREE_CLASS = 915;
const int XSD_TREE_STUMP_CLASS = 916;
const int XSD_DOMESTIC_ANIMAL_CLASS = 929;
const int XSD_GOLD_MINE = 932;
const int XSD_SHORE_FISH = 933;
const int XSD_FARM_CLASS = 949;
const int XSD_LIVESTOCK_CLASS = 958;

int xsdataSequence = 0;
int xsdataVillagers = -1;
int xsdataCreationFailed = 0;
int xsdataWroteOnce = 0;

int xsdataLocalPlayer()
{
    int player = xsUnsyncGetLocalPlayerId();
    if (player < 1)
    {
        player = 1;
    }
    return (player);
}

void xsdataWriteSnapshot()
{
    int player = xsdataLocalPlayer();

    int wood = xsCeilToInt(xsPlayerAttribute(player, XSD_WOOD));
    int food = xsCeilToInt(xsPlayerAttribute(player, XSD_FOOD));
    int gold = xsCeilToInt(xsPlayerAttribute(player, XSD_GOLD));
    int stone = xsCeilToInt(xsPlayerAttribute(player, XSD_STONE));
    int age = xsCeilToInt(xsPlayerAttribute(player, XSD_CURRENT_AGE));

    // XS arrays never go out of scope, so create the villager array once and
    // let xsGetPlayerUnitIds reuse it on every tick.
    if (xsdataVillagers < 0)
    {
        xsdataVillagers = xsArrayCreateInt(512, 0, "xsdataVillagers");
    }
    xsGetPlayerUnitIds(player, XSD_VILLAGER_CLASS, xsdataVillagers);

    int total = xsGetObjectCount(player, XSD_VILLAGER_CLASS);
    int onWood = 0;
    int onFood = 0;
    int onGold = 0;
    int onStone = 0;
    int idle = 0;

    int i = 0;
    while (i < total)
    {
        int unit = xsArrayGetInt(xsdataVillagers, i);
        int target = xsGetUnitTargetUnitId(unit);

        if (target <= 0)
        {
            idle = idle + 1;
        }
        else
        {
            int targetClass = xsGetUnitClass(target);
            if (targetClass == XSD_TREE_CLASS || targetClass == XSD_TREE_STUMP_CLASS)
            {
                onWood = onWood + 1;
            }
            else if (targetClass == XSD_GOLD_MINE)
            {
                onGold = onGold + 1;
            }
            else if (targetClass == XSD_STONE_MINE_CLASS)
            {
                onStone = onStone + 1;
            }
            else if (targetClass == XSD_FORAGE_BUSH_CLASS || targetClass == XSD_PREY_ANIMAL_CLASS || targetClass == XSD_DOMESTIC_ANIMAL_CLASS || targetClass == XSD_SEA_FISH_CLASS || targetClass == XSD_SHORE_FISH || targetClass == XSD_FARM_CLASS || targetClass == XSD_LIVESTOCK_CLASS)
            {
                onFood = onFood + 1;
            }
        }

        i = i + 1;
    }

    int gameTime = xsGetGameTime();
    int sequence = xsdataSequence;
    int check = sequence + gameTime + wood + food + gold + stone + onWood + onFood + onGold + onStone + total + idle + age;

    // Overwrite instead of append: the file always holds one complete snapshot,
    // which keeps it far below the 1 MB limit and avoids a partial record in the
    // middle of the file.
    if (xsCreateFile(false) == false)
    {
        if (xsdataCreationFailed == 0)
        {
            xsdataCreationFailed = 1;
            xsChatData("xsdata: could not create the .xsdat file", 0);
        }
        return;
    }
    xsdataCreationFailed = 0;

    xsWriteInt(XSD_MAGIC);
    xsWriteInt(XSD_VERSION);
    xsWriteInt(sequence);
    xsWriteInt(gameTime);
    xsWriteInt(wood);
    xsWriteInt(food);
    xsWriteInt(gold);
    xsWriteInt(stone);
    xsWriteInt(onWood);
    xsWriteInt(onFood);
    xsWriteInt(onGold);
    xsWriteInt(onStone);
    xsWriteInt(total);
    xsWriteInt(idle);
    xsWriteInt(age);
    xsWriteInt(check);

    xsCloseFile();
    xsdataSequence = xsdataSequence + 1;

    if (xsdataWroteOnce == 0)
    {
        xsdataWroteOnce = 1;
        xsChatData("xsdata: writing snapshots", 0);
    }
}

// main exists so the script can be loaded from a random map or a scenario.
// The rule does the periodic work.
void main()
{
    xsChatData("xsdata: script loaded", 0);
}

rule xsdataTelemetry
active
minInterval 1
maxInterval 1
{
    xsdataWriteSnapshot();
}
