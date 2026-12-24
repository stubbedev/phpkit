<?php
namespace App\Models\Refusing;

use Illuminate\Database\Eloquent\Model;

class OwnQuery extends Model
{
    protected function newBaseQueryBuilder()
    {
        return parent::newBaseQueryBuilder();
    }
}
