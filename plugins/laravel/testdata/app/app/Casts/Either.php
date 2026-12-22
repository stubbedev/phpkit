<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\Castable;

class Either implements Castable
{
    /** @return string|Money */
    public static function castUsing(array $arguments)
    {
        return new Money();
    }
}
