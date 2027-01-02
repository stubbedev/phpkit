<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Priced extends Model
{
    protected $casts = ['price' => Price::class];
}
