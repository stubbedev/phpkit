<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\Castable;

class Inferred implements Castable
{
    public static function castUsing(array $arguments)
    {
        return new Money();
    }
}
