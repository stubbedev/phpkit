<?php
namespace App;

use App\Mail\Receipt;
use App\Models\Customer;

class Order {
    public function __construct(private Customer $customer) {}

    public function total( array $lines ) : int
    {
        return array_sum( $lines );
    }
}
