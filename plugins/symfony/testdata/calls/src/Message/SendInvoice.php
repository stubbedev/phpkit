<?php

namespace App\Message;

final class SendInvoice
{
    public function __construct(public int $order)
    {
    }
}
