<?php
namespace App\Models\Built;

use App\Builders\TrendingBuilder;
use Illuminate\Database\Eloquent\Model;

class ByProperty extends Model
{
    protected static string $builder = TrendingBuilder::class;
}
