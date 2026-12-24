<?php
namespace App\Models\Refusing;

use App\Builders\ForwardingBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(ForwardingBuilder::class)]
class Forwarding extends Model
{
}
