<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\HasBuilder;
use Illuminate\Database\Eloquent\Model;

class ByHasBuilder extends Model
{
    /** @use HasBuilder<TrendingBuilder> */
    use HasBuilder;

    protected static string $builder = TrendingBuilder::class;
}
