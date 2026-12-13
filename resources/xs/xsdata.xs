// xsdata.xs writes one game-state snapshot per second to <scenario>.xsdat.
//
// Install this file in resources\_common\xs and load it from a custom scenario
// (Script Call) or a random map (#includeXS). Use it in single-player only: it
// calls xsUnsyncGetLocalPlayerId and writes a file for the local player.
//
// Each snapshot is little-endian signed 32-bit integers:
//
//	magic, version, sequence, gameTime,
//	wood, food, gold, stone,
//	woodVillagers, foodVillagers, goldVillagers, stoneVillagers,
//	totalVillagers, idleVillagers, age, techBits,
//	one count per building in xsdataBuildings order,
//	one count per military unit in xsdataUnits order, check
//
// techBits sets bit i when xsdataTechs[i] is done. check is the sum of every
// field from sequence to the unit counts. It is written last so a partial
// write is rejected by internal/adapters/xsdata, which keeps the same orders.

const int XSD_MAGIC = 481851953;
const int XSD_VERSION = 3;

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

// Tech state from xsGetTechState. Done means researched.
const int XSD_TECH_DONE = 3;

// Tracked techs, in bit order: bit 0 is Horse Collar, bit 1 is Loom, and so on.
const int XSD_TECH_HORSE_COLLAR = 14;
const int XSD_TECH_LOOM = 22;
const int XSD_TECH_FEUDAL_AGE = 101;
const int XSD_TECH_CASTLE_AGE = 102;
const int XSD_TECH_IMPERIAL_AGE = 103;
const int XSD_TECH_FLETCHING = 199;
const int XSD_TECH_BODKIN_ARROW = 200;
const int XSD_TECH_BOW_SAW = 203;
const int XSD_TECH_DOUBLE_BIT_AXE = 202;
const int XSD_TECH_BLOODLINES = 435;
const int XSD_TECH_WHEELBARROW = 213;

// Tracked buildings, in record order. Each is an object ID.
const int XSD_ARCHERY_RANGE = 10;
const int XSD_BARRACKS = 12;
const int XSD_BLACKSMITH = 18;
const int XSD_FARM = 50;
const int XSD_SIEGE_WORKSHOP = 49;
const int XSD_MILL = 68;
const int XSD_HOUSE = 70;
const int XSD_TOWN_CENTER = 71;
const int XSD_PALISADE_WALL = 72;
const int XSD_WATCH_TOWER = 79;
const int XSD_CASTLE = 82;
const int XSD_MARKET = 84;
const int XSD_STABLE = 86;
const int XSD_MONASTERY = 30;
const int XSD_DOCK = 45;
const int XSD_LUMBER_CAMP = 562;
const int XSD_MINING_CAMP = 584;

// Tracked military units, in record order. Each is an object ID.
const int XSD_ARCHER = 4;
const int XSD_CAVALRY_ARCHER = 39;
const int XSD_CROSSBOWMAN = 24;
const int XSD_HAND_CANNONEER = 5;
const int XSD_BATTERING_RAM = 35;
const int XSD_KNIGHT = 38;
const int XSD_MAN_AT_ARMS = 75;
const int XSD_MILITIA = 74;
const int XSD_SCORPION = 279;
const int XSD_SCOUT_CAVALRY = 448;
const int XSD_SKIRMISHER = 7;
const int XSD_SPEARMAN = 93;
const int XSD_ORGAN_GUN = 1001;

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

    int techBits = 0;
    if (xsGetTechState(XSD_TECH_HORSE_COLLAR, player) == XSD_TECH_DONE) techBits = techBits + 1;
    if (xsGetTechState(XSD_TECH_LOOM, player) == XSD_TECH_DONE) techBits = techBits + 2;
    if (xsGetTechState(XSD_TECH_FEUDAL_AGE, player) == XSD_TECH_DONE) techBits = techBits + 4;
    if (xsGetTechState(XSD_TECH_CASTLE_AGE, player) == XSD_TECH_DONE) techBits = techBits + 8;
    if (xsGetTechState(XSD_TECH_IMPERIAL_AGE, player) == XSD_TECH_DONE) techBits = techBits + 16;
    if (xsGetTechState(XSD_TECH_FLETCHING, player) == XSD_TECH_DONE) techBits = techBits + 32;
    if (xsGetTechState(XSD_TECH_BODKIN_ARROW, player) == XSD_TECH_DONE) techBits = techBits + 64;
    if (xsGetTechState(XSD_TECH_BOW_SAW, player) == XSD_TECH_DONE) techBits = techBits + 128;
    if (xsGetTechState(XSD_TECH_DOUBLE_BIT_AXE, player) == XSD_TECH_DONE) techBits = techBits + 256;
    if (xsGetTechState(XSD_TECH_BLOODLINES, player) == XSD_TECH_DONE) techBits = techBits + 512;
    if (xsGetTechState(XSD_TECH_WHEELBARROW, player) == XSD_TECH_DONE) techBits = techBits + 1024;

    int archeryRange = xsGetObjectCount(player, XSD_ARCHERY_RANGE);
    int barracks = xsGetObjectCount(player, XSD_BARRACKS);
    int blacksmith = xsGetObjectCount(player, XSD_BLACKSMITH);
    int farm = xsGetObjectCount(player, XSD_FARM);
    int siegeWorkshop = xsGetObjectCount(player, XSD_SIEGE_WORKSHOP);
    int mill = xsGetObjectCount(player, XSD_MILL);
    int house = xsGetObjectCount(player, XSD_HOUSE);
    int townCenter = xsGetObjectCount(player, XSD_TOWN_CENTER);
    int palisadeWall = xsGetObjectCount(player, XSD_PALISADE_WALL);
    int watchTower = xsGetObjectCount(player, XSD_WATCH_TOWER);
    int castle = xsGetObjectCount(player, XSD_CASTLE);
    int market = xsGetObjectCount(player, XSD_MARKET);
    int stable = xsGetObjectCount(player, XSD_STABLE);
    int monastery = xsGetObjectCount(player, XSD_MONASTERY);
    int dock = xsGetObjectCount(player, XSD_DOCK);
    int lumberCamp = xsGetObjectCount(player, XSD_LUMBER_CAMP);
    int miningCamp = xsGetObjectCount(player, XSD_MINING_CAMP);

    int buildingSum = archeryRange + barracks + blacksmith + farm + siegeWorkshop + mill + house + townCenter + palisadeWall + watchTower + castle + market + stable + monastery + dock + lumberCamp + miningCamp;

    int archer = xsGetObjectCount(player, XSD_ARCHER);
    int cavalryArcher = xsGetObjectCount(player, XSD_CAVALRY_ARCHER);
    int crossbowman = xsGetObjectCount(player, XSD_CROSSBOWMAN);
    int handCannoneer = xsGetObjectCount(player, XSD_HAND_CANNONEER);
    int batteringRam = xsGetObjectCount(player, XSD_BATTERING_RAM);
    int knight = xsGetObjectCount(player, XSD_KNIGHT);
    int manAtArms = xsGetObjectCount(player, XSD_MAN_AT_ARMS);
    int militia = xsGetObjectCount(player, XSD_MILITIA);
    int scorpion = xsGetObjectCount(player, XSD_SCORPION);
    int scoutCavalry = xsGetObjectCount(player, XSD_SCOUT_CAVALRY);
    int skirmisher = xsGetObjectCount(player, XSD_SKIRMISHER);
    int spearman = xsGetObjectCount(player, XSD_SPEARMAN);
    int organGun = xsGetObjectCount(player, XSD_ORGAN_GUN);

    int unitSum = archer + cavalryArcher + crossbowman + handCannoneer + batteringRam + knight + manAtArms + militia + scorpion + scoutCavalry + skirmisher + spearman + organGun;

    int gameTime = xsGetGameTime();
    int sequence = xsdataSequence;
    int check = sequence + gameTime + wood + food + gold + stone + onWood + onFood + onGold + onStone + total + idle + age + techBits + buildingSum + unitSum;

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
    xsWriteInt(techBits);
    xsWriteInt(archeryRange);
    xsWriteInt(barracks);
    xsWriteInt(blacksmith);
    xsWriteInt(farm);
    xsWriteInt(siegeWorkshop);
    xsWriteInt(mill);
    xsWriteInt(house);
    xsWriteInt(townCenter);
    xsWriteInt(palisadeWall);
    xsWriteInt(watchTower);
    xsWriteInt(castle);
    xsWriteInt(market);
    xsWriteInt(stable);
    xsWriteInt(monastery);
    xsWriteInt(dock);
    xsWriteInt(lumberCamp);
    xsWriteInt(miningCamp);
    xsWriteInt(archer);
    xsWriteInt(cavalryArcher);
    xsWriteInt(crossbowman);
    xsWriteInt(handCannoneer);
    xsWriteInt(batteringRam);
    xsWriteInt(knight);
    xsWriteInt(manAtArms);
    xsWriteInt(militia);
    xsWriteInt(scorpion);
    xsWriteInt(scoutCavalry);
    xsWriteInt(skirmisher);
    xsWriteInt(spearman);
    xsWriteInt(organGun);
    xsWriteInt(check);

    xsCloseFile();
    xsdataSequence = xsdataSequence + 1;

    if (xsdataWroteOnce == 0)
    {
        xsdataWroteOnce = 1;
        xsChatData("xsdata: writing snapshots, version 3", 0);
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
