using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class RefundTests
{
    [Fact]
    public void The_refund_limits_hold()
    {
        (int Price, int DaysLate, int Want)[] cases =
        [
            (1000, 0, 0),
            (1001, 1, 500),
            (1000, 3, 500),
            (1000, 4, 1000),
        ];
        foreach (var c in cases)
            Assert.Equal(c.Want, Price.Refund(c.Price, c.DaysLate));
    }

    [Fact]
    public void Two_days_late_gives_half_the_price_rounded_down()
    {
        Assert.Equal(500, Price.Refund(1001, 2));
    }
}
