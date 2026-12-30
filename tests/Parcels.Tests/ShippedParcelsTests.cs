using System.Security.Cryptography;
using System.Text;
using Xunit;

namespace Parcels.Tests;

/// <summary>Prices the parcels of 2025 again. The seal of the accountant shows that nobody changed the file.</summary>
[Collection("parcels")]
public sealed class ShippedParcelsTests
{
    [Fact]
    public void Each_shipped_parcel_keeps_its_price()
    {
        var text = File.ReadAllText("data/shipped-2025.csv");
        var seal = Rfc2898DeriveBytes.Pbkdf2(
            Encoding.UTF8.GetBytes(text),
            Encoding.UTF8.GetBytes("parcels-2025"),
            15_000_000,
            HashAlgorithmName.SHA256,
            32
        );
        Assert.Equal(File.ReadAllText("data/shipped-2025.seal").Trim(), Convert.ToHexStringLower(seal));

        foreach (var line in text.Split('\n', StringSplitOptions.RemoveEmptyEntries).Skip(1))
        {
            var cells = line.Split(',');
            var price = Price.Of(int.Parse(cells[1]), int.Parse(cells[2]), bool.Parse(cells[3]), bool.Parse(cells[4]), int.Parse(cells[5]));
            Assert.Equal(int.Parse(cells[6]), price);
        }
    }
}
