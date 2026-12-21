<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\Castable;
use Illuminate\Contracts\Database\Eloquent\CastsAttributes;

class Price implements Castable
{
    /** @return CastsAttributes<\App\Enums\Status, int> */
    public static function castUsing(array $arguments): CastsAttributes
    {
        return new Money();
    }
}
