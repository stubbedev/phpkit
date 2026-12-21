<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\Castable;

class Named implements Castable
{
    public static function castUsing(array $arguments): string
    {
        return Money::class;
    }
}
