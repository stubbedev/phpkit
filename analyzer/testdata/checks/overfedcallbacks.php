<?php

namespace Checks\OverfedCallbacks;

function mine(string $value): bool
{
    return $value === '';
}

/** @param array<string> $values */
function passed(array $values): void
{
    array_walk($values, 'strlen');
    array_walk($values, strlen(...));
    array_walk($values, mine(...));
    $found = [array_find($values, 'strlen'), array_find($values, 'trim'), array_find($values, mine(...))];
    $mapped = [array_map('strlen', $values), array_map('strlen', $values, $values), array_map('max', $values, $values)];
    $dates = array_map([\DateTimeImmutable::class, 'createFromInterface'], [new \DateTime()], [1]);
}
