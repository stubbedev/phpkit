<?php
namespace App\Models;

use Database\Factories\Makers\CouponMaker;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

#[\Illuminate\Database\Eloquent\Attributes\UseFactory(\Database\Factories\Makers\BadgeMaker::class)]
class Coupon extends Model
{
    use HasFactory;

    protected static $factory = \Database\Factories\Makers\TicketMaker::class;

    protected static function newFactory(): CouponMaker
    {
        return CouponMaker::new();
    }
}
