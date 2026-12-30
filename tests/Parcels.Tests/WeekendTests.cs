using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class WeekendTests
{
    [Fact]
    public void The_weekend_price_adds_a_quarter_rounded_down()
    {
        Assert.Equal(1250, Price.Weekend(1000));
        Assert.Equal(1251, Price.Weekend(1001));
    }
}
