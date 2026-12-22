<?php
namespace App\Models\Built;

use App\Builders\ModelBuilder;
use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(TrendingBuilder::class)]
class UntypedMethod extends Model
{
    public function newEloquentBuilder($query)
    {
        return new ModelBuilder($query);
    }
}
