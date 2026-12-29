using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class DeliveryTests
{
    [Fact]
    public void The_days_hold()
    {
        (DayOfWeek Day, int Hour, int Zone, int Want)[] cases =
        [
            (DayOfWeek.Monday, 9, 1, 1),
            (DayOfWeek.Monday, 18, 1, 2),
            (DayOfWeek.Tuesday, 9, 2, 2),
            (DayOfWeek.Tuesday, 18, 2, 3),
            (DayOfWeek.Wednesday, 9, 3, 5),
            (DayOfWeek.Wednesday, 18, 3, 6),
            (DayOfWeek.Saturday, 9, 1, 3),
            (DayOfWeek.Sunday, 9, 1, 2),
        ];
        foreach (var c in cases)
            Assert.Equal(c.Want, Delivery.Days(c.Day, c.Hour, c.Zone));
    }
}
