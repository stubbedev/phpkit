<?php

namespace App\Proof;

/**
 * @template T
 * @param T $value
 * @return ($value is null ? 'null' : 'other')
 */
function guessed(mixed $value): string
{
    return 'null';
}

/**
 * @return ($value is null ? 'null' : 'other')
 */
function decided(?int $value): string
{
    if ($value === null) {
        return 'null';
    }

    return 'other';
}

/**
 * @return ($value is not null ? non-empty-string : string)
 */
function negated(?int $value): string
{
    return $value === null ? '' : 'x';
}

/**
 * @param array<string, array<string, int>> $nested
 * @return array<string, mixed>
 */
function created(array $nested, string $outer, string $inner): array
{
    $nested[$outer]['fixed'] = 1;
    $nested['fixed'][$inner] = 1;
    $reference = &$nested['fixed'][$outer];
    $reference = 2;
    preg_match('/a/', 'a', $nested[$inner]);

    return $nested;
}

class Handler
{
    /** @var callable(): int */
    private $callback;

    /** @var callable(): int */
    private $given;

    public function __construct(callable $given)
    {
        $this->given = $given;
    }

    public function run(): int
    {
        return ($this->callback)() + ($this->given)();
    }
}
