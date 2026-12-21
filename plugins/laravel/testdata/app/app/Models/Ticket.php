<?php
namespace App\Models;

use Database\Factories\Makers\TicketMaker;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

class Ticket extends Model
{
    use HasFactory;

    protected static $factory = TicketMaker::class;
}
