<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class File extends Model
{
    protected $casts = ['client_id' => 'integer', 'state' => State::class, 'tags' => 'array'];

    protected static function booted(): void
    {
    }
}
