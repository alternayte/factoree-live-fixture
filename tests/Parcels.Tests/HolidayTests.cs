using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class HolidayTests
{
    [Fact]
    public void The_holiday_price_adds_half_rounded_down()
    {
        Assert.Equal(1500, Price.Holiday(1000));
        Assert.Equal(1501, Price.Holiday(1001));
    }
}
