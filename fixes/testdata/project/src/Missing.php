<?php

declare(strict_types=1);

namespace App;

use App\Shapes\Kind;

enum Color: string
{
    case Red = 'r';
    case Green = 'g';
    case Blue = 'b';
}

final class Missing
{
    private int $known = 1;

    public function calls(Later $later, Kind $kind, string ...$words): void
    {
        $this->away($this->known, 'x', $later, [1], ...$words);
        echo strlen((string) $this->given($later->size())) + $this->known;
        $later->store($kind, $kind, null);
        Later::made(true);
        self::own(name: 1.5);
        $this->count = 3;
        $this->kind = $kind;
        var_dump($later->label);
        var_dump(Later::$all);
    }

    public function passes(Later $later): void
    {
        $later->takes(1);
        $later->takes();
        $later->takes(
            text: 'a',
        );
        $later->wants($later);
        wants();
    }

    public function chosen(Color $color, Color $other, bool $yes, ?int $none): string
    {
        $first = match ($color) {
            Color::Red => 'red',
        };
        $second = match ($other) { Color::Red, Color::Blue => 'red' };
        $third = match ($yes) {
            true => 'yes',
        };

        return $first . $second . $third;
    }

    public function elsewhere(\App\Shapes\Size $size): int
    {
        return match ($size) {
            \App\Shapes\Size::Small => 1,
        };
    }

    public function text(int $n)
    {
        if ($n > 1) {
            return 'more';
        }

        return null;
    }

    public function none()
    {
        $this->known = 2;
    }

    public function each()
    {
        yield 1;
    }

    public function open(int $n)
    {
        if ($n > 1) {
            return 'more';
        }
    }
}

class Later
{
    public function size(): int
    {
        return 1;
    }

    /**
     * @param list<int> $numbers
     */
    public function takes(int $count, string $text, float $by, bool $yes, array $numbers, ?self $next, int $more = 1): void
    {
    }

    public function wants(self $one, self $other): void
    {
    }

    public function overridden()
    {
        return 1;
    }
}

class Latest extends Later
{
    public function overridden()
    {
        return 'a';
    }
}

function wants(mixed $any = 1, int|string $either = 'a', ?int $none = null): void
{
}
