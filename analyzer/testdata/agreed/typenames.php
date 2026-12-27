<?php

declare(strict_types=1);

namespace Agreed\Typenames;

function kinds(mixed $value): int
{
    switch (gettype($value)) {
        case 'integer':
            return 1;
        case 'float':
            return 2;
    }

    return match (gettype($value)) { 'double' => 3, 'nope' => 4, default => 5 };
}

/** @param array<int> $list */
function known(int $i, string|float $s, array $list, ?bool $b): void
{
    echo gettype($i) === 'string';
    echo gettype($s) === 'integer';
    echo gettype($list) === 'array';
    echo gettype($b) === 'null';
}

/** @param class-string $class */
function named(string $class): void
{
    echo $class === 'self';
    echo $class === 'STATIC';
    echo 'int' !== $class;
}
