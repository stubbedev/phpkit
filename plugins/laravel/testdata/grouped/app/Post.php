<?php

namespace App;

use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Model;

final class Post extends Model
{
    protected $casts = ['tags' => 'array', 'votes' => 'integer', 'state' => Listed::class];

    public array $sources = [];

    public function getLabelsAttribute(): array
    {
        return [];
    }

    public function getTitleAttribute(): string
    {
        return '';
    }

    public function getUntypedAttribute()
    {
        return [];
    }

    protected function lineItems(): Attribute
    {
        return Attribute::make(get: static fn (): array => []);
    }
}
