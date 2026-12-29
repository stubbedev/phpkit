<?php

namespace UnsetMagic;

class Bag
{
    /** @var array<string, string> */
    private array $items = [];

    public function __get(string $name): ?string
    {
        return $this->items[$name] ?? null;
    }

    public function __set(string $name, string $value): void
    {
        $this->items[$name] = $value;
    }

    public function __unset(string $name): void
    {
        unset($this->items[$name]);
    }
}

class Readable
{
    public function __get(string $name): string
    {
        return $name;
    }
}

final class Plain
{
    public int $size = 1;
}

function drop(Bag $bag, Readable $readable, Plain $plain): void
{
    unset($bag->first, $bag->second);
    unset($readable->first);
    unset($plain->size);
    unset($plain->missing);
    echo $bag->first;
}

final class Hiding
{
    private string $held = 'held';

    public function __get(string $name): string
    {
        return $this->held . $name;
    }
}

function hidden(Hiding $hiding): string
{
    return $hiding->held . $hiding->absent;
}

print(hidden(new Hiding()));
