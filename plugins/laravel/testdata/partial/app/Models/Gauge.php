<?php
namespace App\Models;

use App\Enums\Kind;
use Illuminate\Database\Eloquent\Model;

class Gauge extends Model
{
    protected $casts = ['kind' => Kind::class];

    protected function casts(): array
    {
        return $this->shared();
    }
}
