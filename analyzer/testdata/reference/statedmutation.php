<?php

namespace StatedMutation;

class Set
{
    /** @var array<string, int> */
    private array $types = ['a' => 1];

    /** @psalm-external-mutation-free */
    public function remove(string $key): bool
    {
        if (isset($this->types[$key])) {
            unset($this->types[$key]);

            return true;
        }

        return false;
    }

    /** @psalm-mutation-free */
    public function isEmpty(): bool
    {
        return $this->types === [];
    }
}

function f1(Set $s): int
{
    if ($s->isEmpty()) {
        return 1;
    }
    $s->remove('a');

    return $s->isEmpty() ? 2 : 3;
}

function f2(Set $s, bool $b): int
{
    if (!$b && $s->isEmpty()) {
        return 1;
    }
    foreach ([1, 2] as $_) {
        $s->remove('a');
    }

    return $s->isEmpty() ? 2 : 3;
}
