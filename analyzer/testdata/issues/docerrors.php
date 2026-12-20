<?php

namespace App\DocErrors;

class Hooked
{
    public int $size {
        /** @return int< */
        get => 1;
    }

    public function __construct(
        public int $width {
            /** @param int< $value */
            set => $value;
        },
    ) {}
}

/** @return list<int */
function declared(): int
{
    return 0;
}

/**
 * @param list<int> $items
 */
function inline(array $items): int
{
    /** @var int< $count */
    $count = 1;
    /** @var list<int $items */
    foreach ($items as $item) {
        $count += $item;
    }
    /** @var array{ */
    $count += 1;
    /** @var int< $count */
    strlen('x');
    /** @psalm-var int< $count */
    $count = 2;
    /** @var int< $count */
    return $count;
}

class HookedAfterAttributes
{
    public int $depth {
        #[\Deprecated]
        final /** @return int< */ get => 1;
    }
}
