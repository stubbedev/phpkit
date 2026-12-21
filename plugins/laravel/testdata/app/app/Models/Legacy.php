<?php
namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Legacy extends Model
{
    protected $table = 'legacy';

    protected $primaryKey = 'legacy_id';

    public $timestamps = false;

    protected $casts = ['payload' => 'array'];
}
