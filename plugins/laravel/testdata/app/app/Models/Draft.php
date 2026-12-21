<?php
namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Draft extends Model
{
    protected $table = 'invoices';

    protected function casts(): array
    {
        $parse = function (string $value) {
            return $value;
        };
        return ['number' => $parse('integer')];
    }
}
