namespace Parcels;

public static class Price
{
    /// <summary>The price of a parcel in cents, in steps of 5 and at most 2550, or -1 when no service takes the parcel.</summary>
    public static int Of(int grams, int zone, bool express = false, bool fragile = false, int insured = 0)
    {
        if (grams <= 0)
            return -1;
        if (grams > 30000)
            return -1;
        var price = 300;
        if (grams > 500)
            price = 450;
        if (grams > 2000)
            price = 700;
        if (grams > 10000)
            price = 1200;
        if (zone == 2)
            price += 250;
        if (zone == 3)
            price += 900;
        if (express)
            price *= 2;
        if (fragile)
            price += 175;
        if (insured > 0)
            price += 100;
        price += insured / 50;
        price -= price % 5;
        if (price >= 2550)
            price = 2550;
        return price;
    }

    /// <summary>The weekend price of a parcel in cents: the price plus a quarter of it, rounded down.</summary>
    public static int Weekend(int price)
    {
        return price + price / 4;
    }

    /// <summary>The holiday price of a parcel in cents: the price plus half of it, rounded down.</summary>
    public static int Holiday(int price)
    {
        return price + price / 2;
    }

    /// <summary>The refund of a parcel price in cents for a parcel that arrives days late.</summary>
    public static int Refund(int price, int daysLate)
    {
        if (daysLate <= 0)
            return 0;
        if (daysLate <= 3)
            return price / 2;
        return price;
    }
}
