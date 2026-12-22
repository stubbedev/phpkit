<?php
namespace App\Models\Built;

use App\Builders\ModelBuilder;
use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(ModelBuilder::class)]
class AttributeOverProperty extends Model
{
    protected static string $builder = TrendingBuilder::class;
}
