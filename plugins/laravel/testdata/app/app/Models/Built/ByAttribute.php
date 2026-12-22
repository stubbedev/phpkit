<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(TrendingBuilder::class)]
class ByAttribute extends Model
{
    public function scopePopular($query): void
    {
    }

    public function scopeHidden($query): void
    {
    }

    public function scopeCount($query): void
    {
    }
}
