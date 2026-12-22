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

    /** @return class-string<\Illuminate\Database\Eloquent\Builder>|false */
    protected function resolveCustomBuilderClass()
    {
        $attributes = (new \ReflectionClass($this))->getAttributes(Attributes\UseEloquentBuilder::class);

        return ! empty($attributes) ? $attributes[0]->newInstance()->builderClass : false;
    }
}
