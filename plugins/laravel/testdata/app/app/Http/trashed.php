<?php
namespace App\Http;

use App\Models\ExpressParcel;
use App\Models\Parcel;
use App\Models\Profile;
use Database\Factories\ParcelFactory;

function trashed(ParcelFactory $factory): void
{
    $trashed = Parcel::factory()->trashed();
    $created = Parcel::factory()->trashed()->create();
    $dated = Parcel::factory()->trashed('2024-01-01')->create();
    $many = Parcel::factory(2)->trashed()->create();
    $counted = Parcel::factory()->trashed()->count(2)->create();
    $inherited = ExpressParcel::factory()->trashed()->create();
    $declared = $factory->trashed();
    $notSoftDeleting = Profile::factory()->trashed();
}
