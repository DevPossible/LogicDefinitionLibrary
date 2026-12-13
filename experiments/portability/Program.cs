using System.Security.Cryptography;
using System.Text;
using System.Text.Json;

var policy = args[1] switch
{
    "up" => MidpointRounding.AwayFromZero,
    "even" => MidpointRounding.ToEven,
    _ => throw new ArgumentException("Unknown tie policy")
};

// A null result denotes the domain error RANGE.
int? Nearest(decimal n, decimal d)
{
    if (n is < 0 or > 100000000 || d is < 1 or > 10000 || n % 1 != 0 || d % 1 != 0)
        return null;
    return (int)decimal.Round(n / d, policy);
}

int? Discount(decimal cents, decimal percent)
{
    if (cents is < 0 or > 1000000 || percent is < 0 or > 100 || cents % 1 != 0 || percent % 1 != 0)
        return null;
    return Nearest(cents * percent, 100);
}

using var input = JsonDocument.Parse(File.ReadAllBytes(args[0]));
int cases = 0;
foreach (var library in input.RootElement.EnumerateArray())
{
    string id = library.GetProperty("id").GetString()!;
    Func<decimal, decimal, int?> operation = id switch
    {
        "example/round" => Nearest,
        "example/discount" => Discount,
        _ => throw new InvalidDataException(id)
    };
    foreach (var test in library.GetProperty("cases").EnumerateArray())
    {
        var pair = test.GetProperty("args");
        var actual = operation(pair[0].GetDecimal(), pair[1].GetDecimal());
        var passed = test.TryGetProperty("result", out var result)
            ? actual == result.GetInt32()
            : actual == null && test.GetProperty("error").GetString() == "RANGE";
        if (!passed)
        {
            Console.Error.WriteLine($"{id}/{test.GetProperty("id").GetString()} failed");
            return 1;
        }
        cases++;
    }
}

int tie = policy == MidpointRounding.ToEven ? 0 : 1;
if (Nearest(1, 2) != tie || Nearest(3, 2) != 2 || Nearest(5001, 10000) != 1 ||
    Nearest(100000001, 2) != null || Nearest(0, 10001) != null || Nearest(1, 1.5m) != null ||
    Discount(1, 50) != tie || Discount(3, 50) != 2 || Discount(1999, 15) != 300 ||
    Discount(1, 101) != null || Discount(1, 0.5m) != null || Discount(1000000, 0) != 0)
    throw new InvalidDataException("Independent probes failed");

var values = new List<int>();
for (int amount = 0; amount <= 500; amount++)
{
    int previous = 0;
    for (int percent = 0; percent <= 100; percent++)
    {
        int saving = Discount(amount, percent) ?? throw new InvalidDataException("Unexpected RANGE");
        if (saving < previous || saving > amount)
            throw new InvalidDataException($"Sweep failed at {amount}, {percent}");
        previous = saving;
        values.Add(saving);
    }
}
var sha256 = Convert.ToHexString(SHA256.HashData(Encoding.ASCII.GetBytes(string.Join(",", values))));
Console.WriteLine(JsonSerializer.Serialize(new { cases, pairs = values.Count, sha256 }));
return 0;
