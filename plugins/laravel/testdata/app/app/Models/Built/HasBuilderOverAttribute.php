<?php
namespace App\Models\Built;

use App\Builders\ModelBuilder;
use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\HasBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(ModelBuilder::class)]
class HasBuilderOverAttribute extends Model
{
    /** @use HasBuilder<TrendingBuilder> */
    use HasBuilder;
}
