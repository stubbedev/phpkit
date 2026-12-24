<?php
namespace App\Models\Refusing;

use Illuminate\Database\Eloquent\Model;

class AnyScope extends Model
{
    public function hasNamedScope($scope)
    {
        return true;
    }
}
