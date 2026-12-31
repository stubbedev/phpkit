<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

final class Tag extends Model
{
    public function scopeShared(Builder $query): mixed
    {
        return new Emptied();
    }

    /** @return TagQuery */
    public function newEloquentBuilder($query)
    {
        return new TagQuery($query, $this);
    }
}
