<?php
namespace App\Models;

use App\Casts\Inferred;
use App\Casts\Money;
use App\Casts\Named;
use App\Casts\Price;
use App\Enums\Status;
use Illuminate\Database\Eloquent\Casts\AsCollection;
use Illuminate\Database\Eloquent\Model;

class Invoice extends Model
{
    protected $casts = ['number' => 'integer', 'total' => 'integer'];

    protected function casts(): array
    {
        return [
            'total' => Money::class,
            'price' => Price::class,
            'named' => Named::class,
            'inferred' => Inferred::class,
            'status' => Status::class,
            'lines' => AsCollection::using(Money::class),
            'paid_at' => 'datetime:Y-m-d',
            'unmigrated' => Money::class,
        ];
    }
}
