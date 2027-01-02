<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Listing extends Model
{
    protected $casts = ['client_id' => 'array'];
}
