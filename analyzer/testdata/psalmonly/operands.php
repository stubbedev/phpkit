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
