<?php

namespace App;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

final class Related extends Model
{
    public function files(): HasMany
    {
        return new HasMany();
    }
}
