<?php
namespace App\Models\Built;

use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder('\App\Builders\ModelBuilder')]
class ByString extends Model
{
}
