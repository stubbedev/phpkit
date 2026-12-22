<?php
namespace App\Models;

use Database\Factories\ExpressParcelFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;

class ExpressParcel extends Parcel
{
    /** @use HasFactory<ExpressParcelFactory> */
    use HasFactory;
}
