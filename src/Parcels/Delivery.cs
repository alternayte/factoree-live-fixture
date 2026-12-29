namespace Parcels;

public static class Delivery
{
    /// <summary>The number of days until a parcel arrives. A parcel leaves on the same day until 14:00.</summary>
    public static int Days(DayOfWeek day, int hour, int zone)
    {
        var days = 1;
        if (hour > 14)
            days += 1;
        if (zone == 2)
            days += 1;
        if (zone == 3)
            days += 4;
        if (day == DayOfWeek.Saturday)
            days += 2;
        if (day == DayOfWeek.Sunday)
            days += 1;
        return days;
    }
}
