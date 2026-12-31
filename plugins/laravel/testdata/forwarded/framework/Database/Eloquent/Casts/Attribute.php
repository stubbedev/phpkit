<?php

namespace Illuminate\Database\Eloquent\Casts;

/**
 * @template TGet
 * @template TSet
 */
class Attribute
{
    public function __construct(public ?\Closure $get = null, public ?\Closure $set = null)
    {
    }

    public static function make(?callable $get = null, ?callable $set = null): static
    {
        return new static($get, $set);
    }
}
