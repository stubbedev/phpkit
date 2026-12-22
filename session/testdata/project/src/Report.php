<?php

namespace App;

function report(Invoice $invoice): string
{
    $id = $invoice->id();
    return strtoupper($id);
}
