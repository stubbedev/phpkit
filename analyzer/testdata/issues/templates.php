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
