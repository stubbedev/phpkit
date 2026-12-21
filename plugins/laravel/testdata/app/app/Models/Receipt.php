<?php
namespace App\Models;

use App\Casts\Money;
use Illuminate\Database\Eloquent\Model;

class Receipt extends Model
{
    protected $table = 'invoices';

    protected $casts = ['number' => 'integer', 'total' => 'integer'];

    /** @return array{total: 'App\Casts\Money', price: Money, status?: 'App\\Enums\\Status', lines: 'encrypted:array', named: true, inferred: class-string, unmigrated: 'integer'} */
    protected function casts(): array
    {
        return [];
    }
}
