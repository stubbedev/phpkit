<?php
namespace App\Models\Built;

use App\Builders\ModelBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(builderClass: ModelBuilder::class)]
class ByNamedArgument extends Model
{
}
