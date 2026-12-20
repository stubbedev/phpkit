<?php

namespace App\Templates;

class Box
{
    /**
     * @template TUnless
     * @param (callable(static): TUnless)|null $callback
     * @return static|TUnless
     */
    public function unless(bool $value, ?callable $callback = null)
    {
        return $callback === null ? $this : $callback($this);
    }

    /**
     * @template TDefault
     * @param TDefault|(\Closure(): TDefault) $default
     * @return TDefault|int
     */
    public function get(string $key, $default = null)
    {
        return 1;
    }
}

/** @param \ReflectionClass<object> $class */
function use_box(Box $box, \ReflectionClass $class): void
{
    $box->unless(true);
    $box->unless(true, fn (Box $b) => 1);
    $box->get('key');
    $class->getAttributes();
}

/**
 * @template TKey of array-key
 * @template TValue
 */
class Map
{
    /** @return static<mixed, TValue> */
    public function keys(): static
    {
        return $this;
    }

    /** @param Map<int, string> $other */
    public function merge(Map $other): void
    {
    }

    /** @param Map<float, string> $other */
    public function wrong(Map $other): void
    {
    }
}
