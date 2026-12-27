<?php

namespace Agreed\InstancesOfUnknown;

/** @param array<string, int> $counts */
function counted(mixed $value, string $class, array $counts): int
{
    return is_a($value, $class) ? $counts[$value] : 0;
}

function named(string $value, string $class): void
{
    if (is_a($value, $class, true)) {
        \Agreed\shown($value);
    }
    if (is_subclass_of($value, $class)) {
        \Agreed\shown($value);
    }
}

function given(mixed $value, string $class): void
{
    if (is_a($value, $class, allow_string: true)) {
        \Agreed\shown($value);
    }
}
