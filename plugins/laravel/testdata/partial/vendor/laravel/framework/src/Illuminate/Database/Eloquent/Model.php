<?php
namespace Illuminate\Database\Eloquent;

abstract class Model
{
    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function query()
    {
    }

    public function __get($key)
    {
    }
}
