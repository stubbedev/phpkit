<?php
namespace App\Models\Built;

use App\Builders\ModelBuilder;
use Illuminate\Database\Eloquent\HasBuilder;
use Illuminate\Database\Eloquent\Model;

class ByGenericHasBuilder extends Model
{
    /** @use HasBuilder<ModelBuilder<static>> */
    use HasBuilder;

    protected static string $builder = ModelBuilder::class;
}
