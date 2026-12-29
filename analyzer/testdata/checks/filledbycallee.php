<?php

namespace Checks\FilledByCallee;

class Item
{
    public function count(): int
    {
        return 1;
    }
}

class Shop
{
    public static ?Item $item = null;

    public static function fill(): bool
    {
        self::$item ??= new Item();
        return true;
    }

    public static function fillAndLose(): bool
    {
        self::fill();
        self::$item = null;
        return true;
    }

    public static function lost(): int
    {
        self::$item = new Item();
        self::fillAndLose();
        return self::$item->count();
    }

    public static function filled(): bool
    {
        self::$item = new Item();
        self::fill();
        return self::$item === null;
    }
}

class Box
{
    public ?Item $item = null;
}

class Holder
{
    public function __construct(private Box $box)
    {
    }

    public function fill(): bool
    {
        $this->box->item ??= new Item();
        return true;
    }

    public function fillBelow(): bool
    {
        return $this->fill();
    }

    public function fillAndLose(): bool
    {
        $this->box->item ??= new Item();
        $this->box->item = null;
        return true;
    }
}

function filled(Holder $holder, Box $box): bool
{
    $box->item = new Item();
    $holder->fillBelow();
    return $box->item === null;
}

function lost(Holder $holder, Box $box): bool
{
    $box->item = new Item();
    $holder->fillAndLose();
    return $box->item === null;
}

function filledFromNull(Holder $holder, Box $box): bool
{
    $box->item = null;
    $holder->fill();
    return $box->item === null;
}
