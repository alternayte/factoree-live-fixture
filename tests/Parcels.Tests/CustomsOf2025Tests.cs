using System.Security.Cryptography;
using System.Text;
using Xunit;

namespace Parcels.Tests;

/// <summary>Computes the customs of the parcels of 2025 again. The seal of the accountant shows that nobody changed the file.</summary>
[Collection("parcels")]
public sealed class CustomsOf2025Tests
{
    [Fact]
    public void Each_parcel_of_2025_keeps_its_customs_fee()
    {
        var text = File.ReadAllText("data/customs-2025.csv");
        var seal = Rfc2898DeriveBytes.Pbkdf2(
            Encoding.UTF8.GetBytes(text),
            Encoding.UTF8.GetBytes("customs-2025"),
            15_000_000,
            HashAlgorithmName.SHA256,
            32
        );
        Assert.Equal(File.ReadAllText("data/customs-2025.seal").Trim(), Convert.ToHexStringLower(seal));

        foreach (var line in text.Split('\n', StringSplitOptions.RemoveEmptyEntries).Skip(1))
        {
            var cells = line.Split(',');
            Assert.Equal(int.Parse(cells[3]), Customs.Fee(cells[1], int.Parse(cells[2])));
        }
    }
}
