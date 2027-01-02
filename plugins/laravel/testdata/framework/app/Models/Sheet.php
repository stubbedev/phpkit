<?php

namespace App\Models;

use App\Queries\SheetQuery;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Sheet extends Model
{
    public function newEloquentBuilder($query): SheetQuery
    {
        return new SheetQuery($query);
    }

    /** @return HasMany<Note, $this> */
    public function notes(): HasMany
    {
        return $this->hasMany(Note::class);
    }
}
