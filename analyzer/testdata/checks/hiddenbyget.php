<?php

namespace Checks\HiddenByGet;

final class Item
{
    public int $runs = 0;

    public function run(): int
    {
        return ++$this->runs;
    }
}

final class Lazy
{
    private ?Item $item = null;

    public function __get(string $name): Item
    {
        return $this->item ??= new Item();
    }

    public function known(): Item
    {
        return $this->item;
    }
}

final class Guarded
{
    private ?Item $item = null;

    public function set(Item $item): void
    {
        $this->item = $item;
    }

    public function __get(string $name): ?Item
    {
        return $this->item;
    }
}

function returned(Lazy $lazy): Item
{
    return $lazy->item;
}

function called(Lazy $lazy): int
{
    return $lazy->item->run();
}

function nullable(Guarded $guarded): int
{
    return $guarded->item->run();
}

print(called(new Lazy()) . returned(new Lazy())->runs);
