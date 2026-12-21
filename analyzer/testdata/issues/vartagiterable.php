<?php

namespace VarTagIterable;

/** @var array */
const SKIPPED = [];

function source(): mixed
{
    return [];
}

/** @return list<mixed> */
function rows(): array
{
    return [];
}

function annotated(): void
{
    /** @var array $plain */
    $plain = source();
    /** @var list<array> $nested */
    $nested = source();
    /** @var \Traversable $traversable */
    $traversable = source();
    /** @var array */
    $unnamed = source();
    foreach ($traversable as $_) {
    }
    /** @var array $row */
    foreach (rows() as $row) {
        echo count($row), count($plain), count($nested), count($unnamed);
    }
    $fn = function (): mixed {
        /** @var array<string, array> $inner */
        $inner = source();
        return $inner;
    };
    $fn();
}
