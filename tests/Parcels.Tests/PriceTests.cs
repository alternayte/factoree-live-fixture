using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class PriceTests
{
    [Fact]
    public void Each_limit_of_the_price_list_holds()
    {
        (int Grams, int Zone, bool Express, bool Fragile, int Insured, int Want)[] cases =
        [
            (0    , 1, false, false, 0   , -1),
            (1    , 1, false, false, 0   , 300),
            (500  , 1, false, false, 0   , 300),
            (501  , 1, false, false, 0   , 450),
            (2000 , 1, false, false, 0   , 450),
            (2001 , 1, false, false, 0   , 700),
            (10000, 1, false, false, 0   , 700),
            (10001, 1, false, false, 0   , 1200),
            (30000, 1, false, false, 0   , 1200),
            (30001, 1, false, false, 0   , -1),
            (400  , 2, false, false, 0   , 550),
            (400  , 3, false, false, 0   , 1200),
            (400  , 1, true , false, 0   , 600),
            (400  , 2, true , false, 0   , 1100),
            (400  , 1, false, true , 0   , 475),
            (400  , 1, false, false, 1   , 400),
            (400  , 1, false, false, 5000, 400),
            (400  , 1, false, false, 5001, 700),
        ];
        foreach (var c in cases)
            Assert.Equal(c.Want, Price.Of(c.Grams, c.Zone, c.Express, c.Fragile, c.Insured));
    }
}
