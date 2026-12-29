<?php

namespace FilledByCallee;

class Item
{
    public function count(): int
    {
        return 1;
    }
}

final class Shop
{
    public static ?Item $item = null;

    /** @var \WeakMap<Shop, string|false>|null */
    private static ?\WeakMap $names = null;

    public static function make(): self
    {
        return new self();
    }

    public static function fill(): bool
    {
        self::$item ??= new Item();
        return true;
    }

    private static function fillBelow(): bool
    {
        return self::fill();
    }

    public static function filled(): int
    {
        self::$item = new Item();
        self::fill();
        return self::$item->count();
    }

    public static function filledBelow(): int
    {
        if (Shop::$item === null) {
            return 0;
        }
        self::fillBelow();
        return Shop::$item->count();
    }

    private function nameOf(int $depth): ?string
    {
        return $depth > 0 ? self::make()->name($depth - 1) : 'last';
    }

    public function name(int $depth): ?string
    {
        self::$names ??= new \WeakMap();
        $name = self::$names[$this] ??= ($this->nameOf($depth) ?? false);

        return $name === false ? null : $name;
    }
}

echo Shop::filled(), Shop::filledBelow(), Shop::make()->name(2), "\n";
