<?php
namespace App\Casting;

use App\Models\Draft;
use App\Models\Invoice;
use App\Models\Receipt;
use App\Models\ReceiptCopy;

function reads(Invoice $invoice, Receipt $receipt, ReceiptCopy $copy, Draft $draft, \App\Models\PartialReceipt $partial): void
{
    $invoiceNumber = $invoice->number;
    $invoiceTotal = $invoice->total;
    $invoicePrice = $invoice->price;
    $invoiceNamed = $invoice->named;
    $invoiceInferred = $invoice->inferred;
    $invoiceStatus = $invoice->status;
    $invoiceLines = $invoice->lines;
    $invoicePaidAt = $invoice->paid_at;
    $invoiceUnmigrated = $invoice->unmigrated;
    $receiptNumber = $receipt->number;
    $receiptTotal = $receipt->total;
    $receiptPrice = $receipt->price;
    $receiptNamed = $receipt->named;
    $receiptInferred = $receipt->inferred;
    $receiptStatus = $receipt->status;
    $receiptLines = $receipt->lines;
    $receiptPaidAt = $receipt->paid_at;
    $receiptUnmigrated = $receipt->unmigrated;
    $copyTotal = $copy->total;
    $draftNumber = $draft->number;
    $partialTotal = $partial->total;
    $partialNumber = $partial->number;
}
