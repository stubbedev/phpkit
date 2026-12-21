<?php
namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Custom extends Model
{
    public function getTable()
    {
        return 'users';
    }
}
