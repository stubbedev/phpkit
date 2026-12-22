<?php
namespace App\Models\Scoped;

use App\Builders\PageBuilder;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Model;

#[UseEloquentBuilder(PageBuilder::class)]
class Page extends Model
{
    public function scopeLong($query): void
    {
    }

    public function scopeHidden($query): void
    {
    }
}
