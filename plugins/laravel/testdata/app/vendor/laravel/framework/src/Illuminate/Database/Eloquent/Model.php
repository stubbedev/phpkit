<?php
namespace Illuminate\Database\Eloquent;

abstract class Model
{
    /** @use HasCollection<\Illuminate\Database\Eloquent\Collection<array-key, static & self>> */
    use HasCollection;

    /** @return \Illuminate\Database\Eloquent\Builder<static> */
    public static function query()
    {
    }

    /** @return \Illuminate\Database\Eloquent\Builder<*> */
    public function newEloquentBuilder($query)
    {
    }

    public function __get($key)
    {
    }

    public function __call($method, $parameters)
    {
    }

    public static function __callStatic($method, $parameters)
    {
    }
}
