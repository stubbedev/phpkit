<?php

declare(strict_types=1);

namespace Implicit;

final class Undeclared implements \ArrayAccess
{
    public function __toString(): string
    {
        throw new \Error('text');
    }

    public function __get(string $name): int
    {
        throw new \TypeError('get');
    }

    public function __set(string $name, int $value): void
    {
        throw new \TypeError('set');
    }

    public function __isset(string $name): bool
    {
        throw new \TypeError('isset');
    }

    public function __unset(string $name): void
    {
        throw new \TypeError('unset');
    }

    public function offsetGet(mixed $offset): int
    {
        throw new \ValueError('offsetGet');
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        throw new \ValueError('offsetSet');
    }

    public function offsetExists(mixed $offset): bool
    {
        throw new \ValueError('offsetExists');
    }

    public function offsetUnset(mixed $offset): void
    {
        throw new \ValueError('offsetUnset');
    }
}

function plain(): void
{
    throw new \Error('plain');
}

function calls(Undeclared $s): void
{
    plain();
    $s->__toString();
    echo $s;
    echo 'a' . $s;
    echo "a$s";
    (string) $s;
    strlen((string) $s);
    trim($s);
    $s == 'a';
    in_array('a', [$s]);
    echo $s->absent;
    $s->absent = 1;
    isset($s->absent);
    unset($s->absent);
    echo $s['a'];
    $s['a'] = 1;
    isset($s['a']);
    unset($s['a']);
    empty($s['a']);
}
