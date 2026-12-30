using Xunit;

namespace Parcels.Tests;

[Collection("parcels")]
public sealed class CustomsTests
{
    [Fact]
    public void The_customs_fee_starts_above_the_free_value()
    {
        Assert.Equal(0, Customs.Fee("DE", 487));
        Assert.Equal(720, Customs.Fee("DE", 488));
        Assert.Equal(0, Customs.Fee("US", 2279));
        Assert.Equal(1080, Customs.Fee("US", 2280));
        Assert.Equal(0, Customs.Fee("JP", 2114));
        Assert.Equal(286, Customs.Fee("JP", 2115));
        Assert.Equal(-1, Customs.Fee("XX", 100));
    }
}
