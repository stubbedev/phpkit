<?php

namespace LambdasOfProperties;

final class Item
{
    public ?int $count = null;
}

final class Holder
{
    public ?Item $item = null;

    /** @return array<mixed> */
    public function arrow(): array
    {
        $held = $this->item;
        if ($held === null || $this->item === null || $held->count === null) {
            return [];
        }
        return array_map(fn (int $number): array => [$this->item->count = null, $held->count === null], [1]);
    }

    /** @return array<mixed> */
    public function arrowLater(): array
    {
        $held = $this->item;
        if ($held === null || $this->item === null || $held->count === null) {
            return [];
        }
        $later = fn (): array => [$this->item->count = null, $held->count === null];
        return $later();
    }

    /** @return array<mixed> */
    public function arrowOfReplaced(): array
    {
        $held = $this->item;
        if ($held === null || $this->item === null || $held->count === null) {
            return [];
        }
        $later = fn (): array => [$this->item->count = null, $held->count === null];
        $this->item = new Item();
        return $later();
    }

    /** @return array<mixed> */
    public function closureOfReplaced(): array
    {
        $held = $this->item;
        if ($held === null) {
            return [];
        }
        $later = function () use ($held): bool {
            if ($held->count === null || $this->item === null) {
                return false;
            }
            $this->item->count = null;
            return $held->count === null;
        };
        $this->item = new Item();
        return [$later()];
    }

    /** @return array<mixed> */
    public function arrowThroughAnother(): array
    {
        $first = $this->item;
        $held = $first;
        if ($held === null || $this->item === null || $held->count === null) {
            return [];
        }
        return array_map(fn (int $number): array => [$this->item->count = null, $held->count === null], [1]);
    }

    /** @return array<mixed> */
    public function closure(): array
    {
        $held = $this->item;
        if ($held === null || $this->item === null) {
            return [];
        }
        return array_map(function (int $number) use ($held): bool {
            if ($held->count === null || $this->item === null) {
                return false;
            }
            $this->item->count = null;
            return $held->count === null;
        }, [1]);
    }

    /** @return array<mixed> */
    public function staticArrow(Holder $other): array
    {
        $held = $other->item;
        if ($held === null || $other->item === null || $held->count === null) {
            return [];
        }
        return array_map(static fn (int $number): array => [$other->item->count = null, $held->count === null], [1]);
    }

    /** @return array<mixed> */
    public function staticArrowOfThis(): array
    {
        $same = $this;
        $held = $this->item;
        if ($held === null || $this->item === null || $same->item === null || $held->count === null) {
            return [];
        }
        return array_map(static fn (int $number): array => [$same->item->count = null, $held->count === null], [1]);
    }

    /** @return array<mixed> */
    public function staticClosure(Holder $other): array
    {
        $held = $other->item;
        if ($held === null) {
            return [];
        }
        return array_map(static function (int $number) use ($other, $held): bool {
            if ($held->count === null || $other->item === null) {
                return false;
            }
            $other->item->count = null;
            return $held->count === null;
        }, [1]);
    }

    /** @return array<mixed> */
    public function closureOfThis(): array
    {
        $first = $this;
        $same = $first;
        if ($this->item === null) {
            return [];
        }
        return array_map(function (int $number) use ($same): bool {
            $same->item = null;
            return $this->item === null;
        }, [1]);
    }
}

foreach (['arrow', 'arrowLater', 'arrowOfReplaced', 'arrowThroughAnother', 'closure', 'staticArrowOfThis', 'closureOfThis', 'closureOfReplaced'] as $method) {
    $holder = new Holder();
    $holder->item = new Item();
    $holder->item->count = 1;
    echo $method, ' ', json_encode($holder->$method()), "\n";
}
foreach (['staticArrow', 'staticClosure'] as $method) {
    $holder = new Holder();
    $holder->item = new Item();
    $holder->item->count = 1;
    echo $method, ' ', json_encode($holder->$method($holder)), "\n";
}
