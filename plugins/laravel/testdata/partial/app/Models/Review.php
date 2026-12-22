<?php
namespace App\Models;

use App\Builders\ReviewBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(ReviewBuilder::class)]
class Review extends Model
{
}
