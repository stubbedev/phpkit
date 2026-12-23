<?php

namespace HeldFacts;

class Item
{
}

/** @param list<mixed> $items */
function annotated(array $items): int
{
    $seen = 0;
    /** @var Item $item */
    foreach ($items as $item) {
        $one = $item;
        $seen++;
    }
    $after = $items;
    return $seen + count($after);
}

final class Holder
{
    public ?string $open = null;
    private ?string $own = null;
    private ?string $closed = null;
    public readonly string $fixed;

    public function __construct()
    {
        $this->fixed = 'a';
    }

    /**
     * @param callable(): mixed $any
     * @param pure-callable(int): int $pure
     */
    public function calls(callable $any, callable $pure): void
    {
        $this->open = 'x';
        $this->own = 'y';
        $this->closed = 'z';
        $any();
        $open = $this->open;
        $own = $this->own;
        $closed = $this->closed;
        $this->open = 'x';
        call_user_func($any);
        $called = $this->open;
        $this->open = 'x';
        $pure(1);
        $kept = $this->open;
        $this->open = 'x';
        array_map(function (int $i): int {
            $this->open = null;
            return $i;
        }, [1]);
        $mapped = $this->open;
        $this->open = 'x';
        array_map(strtoupper(...), ['a']);
        $elsewhere = $this->open;
        $this->open = 'x';
        $piped = 1 |> (fn (int $i): int => $i + 1);
        $still = $this->open;
        if ($this->fixed === 'a') {
            $any();
            $fixed = $this->fixed;
        }
    }

    public function own(?string $own): void
    {
        $this->own = $own;
    }
}
