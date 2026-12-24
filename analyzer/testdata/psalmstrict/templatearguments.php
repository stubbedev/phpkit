<?php

namespace App\TemplateArguments;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Items
{
    /** @var array<TKey, TValue> */
    public array $items = [];

    /** @param TValue $value */
    public function push($value): void
    {
        $this->items[] = $value;
    }

    /** @param TKey $key */
    public function forget($key): void
    {
        unset($this->items[$key]);
    }

    /** @param TValue|null $value */
    public function maybe($value): void {}

    /** @param array<TKey, TValue> $values */
    public function fill(array $values): void {}

    /**
     * @template TOther
     * @param TOther $value
     * @return TOther
     */
    public function same($value) { return $value; }

    /** @param TValue $known */
    public function pass(mixed $value, $known, $untyped): void
    {
        $this->push($value);
        $this->push($untyped);
        $this->push($known);
        $this->push(1);
        $this->maybe($value);
        $this->fill([$value]);
        $this->forget($value);
        $this->same($value);
    }

    public function chosen(mixed $value): void
    {
        foreach ($this->items as $item) {
            if ($item === $value) {
                $this->push($value);
            }
            $this->push($item);
        }
    }
}

/** @param Items<int, string> $items */
function strings(Items $items, mixed $value): void
{
    $items->push($value);
}

/** @param Items<int, mixed> $items */
function anything(Items $items, mixed $value): void
{
    $items->push($value);
}

/**
 * @template T
 * @param T $value
 * @return T
 */
function identity($value) { return $value; }

function called(mixed $value): void
{
    identity($value);
}
