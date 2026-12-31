<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

final class Post extends Model
{
    public function scopeRecent(Builder $query): Builder
    {
        return $query;
    }

    public function scopeNarrowed(Builder $query): void
    {
    }

    public function scopeUntyped(Builder $query)
    {
        return new Emptied();
    }

    public function scopeShared(Builder $query): Builder
    {
        return $query;
    }

    public function scopeOther(Builder $query): Emptied
    {
        return new Emptied();
    }

    /** @return HasMany<Tag, $this> */
    public function tags(): HasMany
    {
        return new HasMany(Tag::query());
    }
}
