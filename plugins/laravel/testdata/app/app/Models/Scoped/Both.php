<?php
namespace App\Models\Scoped;

use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Model;

class Both extends Model
{
    public function scopeListed($query): void
    {
    }

    #[Scope]
    protected function listed($query): void
    {
    }
}
