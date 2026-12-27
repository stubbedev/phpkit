<?php

declare(strict_types=1);

namespace TypeNames;

function added(int $i, int $j): bool
{
    $sum = $i + $j;

    return gettype($sum) === 'double';
}

/** @param resource $handle */
function closed($handle): bool
{
    return gettype($handle) === 'resource (closed)';
}

/** @param closed-resource|int $handle */
function closedOr($handle): bool
{
    return gettype($handle) === 'resource (closed)';
}

/**
 * @template T
 * @param T $value
 */
function closedAny(mixed $value): bool
{
    return gettype($value) === 'resource (closed)';
}

/** @param class-string $class */
function aliased(string $class): bool
{
    return $class === 'some alias' || $class === 'App\Unknown';
}

var_dump(added(PHP_INT_MAX, 1));
$handle = fopen('php://memory', 'r');
if ($handle !== false) {
    fclose($handle);
    var_dump(closed($handle), closedAny($handle));
}
class_alias(\ArrayObject::class, 'some alias');
var_dump(aliased('some alias'));
