<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(\stdClass::class)]
class NotABuilder extends Model
{
    protected static string $builder = TrendingBuilder::class;
}
