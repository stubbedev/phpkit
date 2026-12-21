<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class PartialReceipt extends Model
{
    protected $table = 'invoices';

    protected $casts = ['total' => 'integer', ...self::UNREADABLE];
}
