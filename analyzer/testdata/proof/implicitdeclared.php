<?php

declare(strict_types=1);

namespace ImplicitDeclared;

final class Declared implements \ArrayAccess
{
    /** @throws \Error */
    public function __toString(): string
    {
        throw new \Error('text');
    }

    /** @throws \Error */
    public function __get(string $name): int
    {
        throw new \TypeError('get');
    }

    /** @throws \Error */
    public function __set(string $name, int $value): void
    {
        throw new \TypeError('set');
    }

    /** @throws \Error */
    public function __isset(string $name): bool
    {
        throw new \TypeError('isset');
    }

    /** @throws \Error */
    public function __unset(string $name): void
    {
        throw new \TypeError('unset');
    }

    /** @throws \Error */
    public function offsetGet(mixed $offset): int
    {
        throw new \ValueError('offsetGet');
    }

    /** @throws \Error */
    public function offsetSet(mixed $offset, mixed $value): void
    {
        throw new \ValueError('offsetSet');
    }

    /** @throws \Error */
    public function offsetExists(mixed $offset): bool
    {
        throw new \ValueError('offsetExists');
    }

    /** @throws \Error */
    public function offsetUnset(mixed $offset): void
    {
        throw new \ValueError('offsetUnset');
    }
}

/** @throws \Error */
function plain(): void
{
    throw new \Error('plain');
}

function calls(Declared $s): void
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
