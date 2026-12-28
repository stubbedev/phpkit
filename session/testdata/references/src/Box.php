<?php

namespace App;

trait Named
{
    protected string $label = '';

    public function rename(string $label): static
    {
        $this->label = $label;

        return $this;
    }
}

class Box implements Shape
{
    use Named;

    public static int $made = 0;

    /** @param Box|null $inner the box in this Box */
    public function __construct(protected int $width, public ?Box $inner = null)
    {
        self::$made++;
        if ($width < 0) {
            $width = 0;
        }
        $check = function () use ($width): int {
            return $width;
        };
        $other = function (int $width): int {
            return $width;
        };
        $wide = array_map(fn (int $width): int => $width, [1]);
        $sum = array_map(fn (int $more): int => $width + $more, [$check(), $other(2)] + $wide);
        error_log(implode(',', $sum));
    }

    public function area(): int
    {
        return $this->width * $this->width;
    }

    public function __toString(): string
    {
        return $this->label . self::UNIT;
    }

    private function secret(): int
    {
        return $this->area();
    }

    public function told(): int
    {
        return $this->secret();
    }
}

final class Crate extends Box
{
    public function area(): int
    {
        return parent::area() + 1;
    }

    private function secret(): string
    {
        return $this->label;
    }

    public function whispers(): string
    {
        return $this->secret();
    }
}

final class Room
{
    public function area(): int
    {
        return 9;
    }
}

enum Size: string
{
    case Small = 's';
    case Large = 'l';

    const DEFAULT = self::Small;
}
