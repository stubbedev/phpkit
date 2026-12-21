<?php
namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\CastsAttributes;

/**
 * @implements CastsAttributes<float, float>
 */
class Money implements CastsAttributes
{
    public function get($model, string $key, mixed $value, array $attributes): float
    {
        return 0.0;
    }
}
