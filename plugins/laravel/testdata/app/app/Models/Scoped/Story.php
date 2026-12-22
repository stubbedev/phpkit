<?php
namespace App\Models\Scoped;

use App\Builders\ModelBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(ModelBuilder::class)]
class Story extends Model
{
    public function scopeTrending($query): void
    {
    }

    public function scopeLong($query): void
    {
    }
}
