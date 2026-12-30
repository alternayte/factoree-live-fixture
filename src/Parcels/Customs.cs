namespace Parcels;

/// <summary>What the customs of a country take for a parcel.</summary>
public static class Customs
{
    private static readonly Dictionary<string, (int Fee, int FreeUpTo)> Countries = new()
    {
        ["AD"] = (1992, 1130),
        ["AE"] = (2432, 926),
        ["AL"] = (2047, 760),
        ["AR"] = (1990, 647),
        ["AT"] = (2220, 1668),
        ["AU"] = (2545, 801),
        ["BA"] = (917, 318),
        ["BE"] = (896, 903),
        ["BG"] = (2236, 2234),
        ["BR"] = (2088, 2029),
        ["CA"] = (2719, 929),
        ["CH"] = (2654, 1647),
        ["CL"] = (902, 1444),
        ["CN"] = (525, 668),
        ["CY"] = (1969, 1365),
        ["CZ"] = (1382, 2376),
        ["DE"] = (720, 487),
        ["DK"] = (511, 1573),
        ["EE"] = (2346, 361),
        ["EG"] = (2980, 576),
        ["ES"] = (2738, 2031),
        ["FI"] = (311, 2292),
        ["FR"] = (2578, 2371),
        ["GB"] = (1762, 1599),
        ["GE"] = (1995, 1029),
        ["GR"] = (2818, 1719),
        ["HK"] = (2661, 2030),
        ["HR"] = (2802, 850),
        ["HU"] = (785, 1706),
        ["IE"] = (2692, 1120),
        ["IL"] = (201, 1041),
        ["IN"] = (2304, 2216),
        ["IS"] = (398, 393),
        ["IT"] = (383, 818),
        ["JP"] = (286, 2114),
        ["KR"] = (919, 891),
        ["LI"] = (1130, 1653),
        ["LT"] = (2596, 1675),
        ["LU"] = (263, 442),
        ["LV"] = (2040, 1446),
        ["MA"] = (1476, 865),
        ["MC"] = (1944, 1730),
        ["MD"] = (2560, 1980),
        ["ME"] = (940, 2438),
        ["MK"] = (2266, 995),
        ["MT"] = (1097, 1242),
        ["MX"] = (2762, 918),
        ["NL"] = (1344, 1475),
        ["NO"] = (2187, 1592),
        ["NZ"] = (158, 1012),
        ["PL"] = (2853, 2301),
        ["PT"] = (488, 2094),
        ["RO"] = (2013, 781),
        ["RS"] = (2822, 206),
        ["SE"] = (1279, 389),
        ["SG"] = (1806, 2361),
        ["SI"] = (2397, 1607),
        ["SK"] = (480, 1863),
        ["TR"] = (1180, 2210),
        ["UA"] = (1431, 2150),
        ["US"] = (1080, 2279),
        ["ZA"] = (2240, 479),
    };

    /// <summary>The customs fee in cents, or -1 for a country that no service reaches.</summary>
    public static int Fee(string country, int value)
    {
        if (!Countries.TryGetValue(country, out var rule))
            return -1;
        return value <= rule.FreeUpTo ? 0 : rule.Fee;
    }
}
