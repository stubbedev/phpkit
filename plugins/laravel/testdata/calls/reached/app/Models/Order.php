<?php

namespace App\Models;

use App\Events\OrderSaved;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Order extends Model
{
    protected $dispatchesEvents = ['saved' => OrderSaved::class];

    protected $touches = ['customer'];

    /** @return BelongsTo<Customer, $this> */
    public function customer(): BelongsTo
    {
        return $this->belongsTo(Customer::class);
    }

    public function ship(): void
    {
        $this->fireModelEvent('shipped');
    }
}
