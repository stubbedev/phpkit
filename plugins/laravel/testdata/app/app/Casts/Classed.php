<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\Castable;

class Classed implements Castable
{
    /** @return class-string<Money> */
    public static function castUsing(array $arguments): string
    {
        return Money::class;
    }
}
