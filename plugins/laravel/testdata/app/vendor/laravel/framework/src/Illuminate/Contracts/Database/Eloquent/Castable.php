<?php
namespace Illuminate\Contracts\Database\Eloquent;

interface Castable
{
    /**
     * @return class-string<CastsAttributes>|CastsAttributes
     */
    public static function castUsing(array $arguments);
}
