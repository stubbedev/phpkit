<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;

#[UseEloquentBuilder(TrendingBuilder::class)]
trait Trending
{
}
