<?php
namespace Illuminate\Contracts\Database\Eloquent;

/**
 * @template TGet
 * @template TSet
 */
interface CastsAttributes
{
    /**
     * @param  array<string, mixed>  $attributes
     * @return TGet|null
     */
    public function get($model, string $key, mixed $value, array $attributes);
}
