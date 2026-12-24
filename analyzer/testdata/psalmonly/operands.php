<?php

namespace App\Operands;

class Sums
{
    public ?string $label = null;

    public function mixed(int $count, float $rate, int|float $either): float
    {
        $sum = $count + $rate;
        $sum += $either;
        $same = $count + 2;
        $floats = $rate * 1.5;
        $power = $count ** $rate;

        return $sum + $same + $floats + $power;
    }

    public function parsed(string $hex): int
    {
        $color = hexdec($hex);

        return $color & 0xFF;
    }

    public function parsedAtOnce(string $digits, int $count): string
    {
        $octal = octdec($digits);

        return ($count + hexdec($digits)) . ($octal & 7) . (bindec($digits) - 1) . (hexdec($digits) + 1.5);
    }

    public function joined(float $rate, bool $flag, int $count): string
    {
        return $rate . $flag . $count . $this->label;
    }

    public function formatted(string $path): string
    {
        return sprintf('%s %s %d', $this->label, strrpos($path, '/'), 3) . sprintf('%s', $path);
    }
}

function outside(int $count, float $rate): float
{
    return $count + $rate;
}

/**
 * @param array<string, string> $names
 * @param string[]              $all
 */
function sums(array $names, array $all, string $class): void
{
    foreach ($all + class_uses($class, false) as $used) {
        echo $used;
    }
    $own = class_implements($class, false);
    foreach ($names as $name) {
        unset($own[$name]);
    }
    foreach ($own ?: [] as $kept) {
        echo $kept;
    }
}

final class Shares
{
    public function kept(int $parts, int $people): float
    {
        $share = $parts / $people;

        return $share + 1;
    }

    public function direct(int $parts, int $people): float
    {
        return ($parts / $people + $parts) * 2;
    }

    public function raised(int $parts): float
    {
        return $parts ** -1 + 1;
    }

    public function whole(int $parts, int $people): int
    {
        return intdiv($parts, $people) + 1;
    }

    public function parsed(string $digits): int
    {
        return (int) (hexdec($digits) + 1);
    }

    public function fractions(float $parts, float $people): float
    {
        return $parts / $people + 1.5;
    }
}

final class Steps
{
    public function divided(int $parts, int $people): float
    {
        $share = $parts / $people;
        $share++;
        --$share;

        return $share;
    }

    public function either(int|float $either): int|float
    {
        ++$either;

        return $either;
    }

    public function plain(int $count, float $rate): string
    {
        $count++;
        $rate--;

        return $rate . $count;
    }

    /** @param numeric-string|float $digits */
    public function numeric(string|float $digits): mixed
    {
        $digits++;

        return $digits;
    }

    public function parsed(string $hex): int|float
    {
        $color = hexdec($hex);
        $color++;

        return $color;
    }
}
