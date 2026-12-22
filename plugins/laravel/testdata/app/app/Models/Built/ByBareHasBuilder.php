<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\HasBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(TrendingBuilder::class)]
class ByBareHasBuilder extends Model
{
    use HasBuilder;
}
