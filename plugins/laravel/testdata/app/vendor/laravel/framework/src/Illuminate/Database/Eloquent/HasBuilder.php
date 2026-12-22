<?php
namespace Illuminate\Database\Eloquent;

/**
 * @template TBuilder of \Illuminate\Database\Eloquent\Builder
 */
trait HasBuilder
{
    /** @return TBuilder */
    public static function query()
    {
        return parent::query();
    }

    /** @return TBuilder */
    public function newEloquentBuilder($query)
    {
        return parent::newEloquentBuilder($query);
    }

    /** @return TBuilder */
    public function newQuery()
    {
        return parent::newQuery();
    }

    /** @return TBuilder */
    public static function with($relations)
    {
        return parent::with($relations);
    }
}
