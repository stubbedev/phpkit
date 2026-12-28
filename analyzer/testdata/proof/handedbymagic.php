<?php

namespace HandedByMagic;

final class Sizes
{
    /** @var array<string, int> */
    private array $sizes = ['x' => 1];

    /** @return int */
    public function &__get(string $name): mixed
    {
        if (!isset($this->sizes[$name])) {
            $this->sizes[$name] = 0;
        }
        return $this->sizes[$name];
    }

    public function x(): int
    {
        return $this->sizes['x'] ?? 0;
    }
}

final class Lists
{
    /** @var list<int> */
    private array $list = [];

    /** @return list<int> */
    public function &__get(string $name): array
    {
        return $this->list;
    }

    public function first(): int
    {
        return $this->list[0] ?? 0;
    }
}

final class Copies
{
    /** @var list<int> */
    private array $list = [];

    /** @return list<int> */
    public function __get(string $name): array
    {
        return $this->list;
    }
}

class Open
{
    /** @var int */
    private $size = 1;

    /** @return int */
    public function &size(): mixed
    {
        return $this->size;
    }

    /** @return int */
    public static function &shared(): mixed
    {
        /** @var int $shared */
        static $shared = 1;
        return $shared;
    }
}

function &statedStatic(): mixed
{
    /** @var int */
    static $size = 1;
    return $size;
}

function &unstatedStatic(): int
{
    static $size = 1;
    return $size;
}

function &anyStatic(): mixed
{
    static $size = 1;
    return $size;
}

function &statedGlobal(): mixed
{
    /** @var int $handedSize */
    global $handedSize;
    return $handedSize;
}

function magicWritten(Sizes $sizes): int
{
    $size = &$sizes->x;
    $size = 'text';
    return $sizes->x();
}

function magicFits(Sizes $sizes): int
{
    $size = &$sizes->x;
    $size = 5;
    return $sizes->x();
}

function itemWritten(Lists $lists): int
{
    $lists->any[] = 'text';
    return $lists->first();
}

function itemFits(Lists $lists): int
{
    $lists->any[] = 5;
    return $lists->first();
}

function copyTaken(Copies $copies): void
{
    $list = $copies->any;
    $list[] = 5;
}

function madeWritten(): void
{
    $open = new Open();
    $size = &$open->size();
    $size = 'text';
}

function madeFits(): void
{
    $open = new Open();
    $size = &$open->size();
    $size = 5;
}

function givenFits(Open $open): void
{
    $size = &$open->size();
    $size = 5;
}

function sharedWritten(): void
{
    $size = &Open::shared();
    $size = 'text';
}

function sharedFits(): void
{
    $size = &Open::shared();
    $size = 5;
}

function statedWritten(): void
{
    $size = &statedStatic();
    $size = 'text';
}

function statedFits(): void
{
    $size = &statedStatic();
    $size = 5;
}

function unstatedWritten(): void
{
    $size = &unstatedStatic();
    $size = 'text';
}

function unstatedFits(): void
{
    $size = &unstatedStatic();
    $size = 5;
}

function anyWritten(): void
{
    $size = &anyStatic();
    $size = 'text';
}

function globalWritten(): void
{
    $size = &statedGlobal();
    $size = 'text';
}

function globalFits(): void
{
    $size = &statedGlobal();
    $size = 5;
}
