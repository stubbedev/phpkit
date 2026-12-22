<?php
namespace App\Models;

use App\Enums\Kind;
use Illuminate\Database\Eloquent\Model;

class Metric extends Model
{
    protected $casts = ['kind' => Kind::class, 'seen_at' => 'datetime', 'labels' => 'array'];
}
