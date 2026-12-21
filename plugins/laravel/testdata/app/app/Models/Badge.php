<?php
namespace App\Models;

use Database\Factories\Makers\BadgeMaker;
use Illuminate\Database\Eloquent\Attributes\UseFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

#[UseFactory(BadgeMaker::class)]
class Badge extends Model
{
    use HasFactory;
}
