<?php

namespace VarTagArrayConstants;

const PAIR = [1, 2];

class Limits
{
    const PAIR = [1, 2];
    const NAMED = ['a' => 'x', 'b' => 'y'];
    const NONE = [];
    const NESTED = [[1], [2]];
    const SOME_EMPTY = [[], [1]];
    const KEYED = ['a' => [1, 2], 'b' => []];

    public function wrong(): void
    {
        /** @var list<int> $widened */
        $widened = self::PAIR;
        /** @var iterable<string> $iterable */
        $iterable = self::PAIR;
        /** @var array<int, string> $keys */
        $keys = self::NAMED;
        /** @var iterable<list<int>> $nested */
        $nested = self::NESTED;
        /** @var list<list<int>> $someEmpty */
        $someEmpty = self::SOME_EMPTY;
        /** @var array<string, list<int>> $keyed */
        $keyed = self::KEYED;
        /** @var string $scalar */
        $scalar = self::PAIR;
        /** @var \Traversable<int> $traversable */
        $traversable = self::PAIR;
        /** @var array{1, 3} $shape */
        $shape = self::PAIR;
        /** @var list<string> $global */
        $global = PAIR;
        /** @var iterable<string> $globalIterable */
        $globalIterable = PAIR;
        var_dump($widened, $iterable, $keys, $nested, $someEmpty, $keyed, $scalar, $traversable, $shape, $global, $globalIterable);
    }

    public function fitting(): void
    {
        /** @var array{1, 2} $exact */
        $exact = self::PAIR;
        /** @var list<1|2> $values */
        $values = self::PAIR;
        /** @var non-empty-array<int, 1|2> $nonEmpty */
        $nonEmpty = self::PAIR;
        /** @var list<int>|null $nullable */
        $nullable = self::PAIR;
        /** @var list<string> $none */
        $none = self::NONE;
        /** @var array<string, list<1|2>> $keyed */
        $keyed = self::KEYED;
        /** @var mixed $anything */
        $anything = self::PAIR;
        /** @var list<int> $global */
        $global = PAIR;
        /** @var iterable<int> $globalIterable */
        $globalIterable = PAIR;
        var_dump($exact, $values, $nonEmpty, $nullable, $none, $keyed, $anything, $global, $globalIterable);
    }
}

function literals(): void
{
    /** @var iterable<string> $iterable */
    $iterable = [1, 2];
    /** @var list<int> $widened */
    $widened = [1, 2];
    /** @var list<string> $mixedItems */
    $mixedItems = ['a', [1]];
    /** @var array<int, int> $keys */
    $keys = ['a' => 1];
    /** @var list<int> $withConstant */
    $withConstant = [PAIR, true];
    /** @var list<list<string>> $nested */
    $nested = [[1]];
    /** @var string $scalar */
    $scalar = [1];
    var_dump($iterable, $widened, $mixedItems, $keys, $withConstant, $nested, $scalar);
}
