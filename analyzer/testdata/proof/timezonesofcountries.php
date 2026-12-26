<?php

namespace TimezonesOfCountries;

use DateTimeZone;

/** @return list<string> */
function without(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY); }
/** @return list<string> */
function withNull(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, null); }
/** @return list<string> */
function short(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, 'D'); }
/** @return list<string> */
function long(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, 'DKK'); }
/** @return list<string> */
function given(string $country): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, $country); }
/** @return list<string> */
function anyGroup(int $group): array { return DateTimeZone::listIdentifiers($group); }
/** @return list<string> */
function named(): array { return DateTimeZone::listIdentifiers(countryCode: '', timezoneGroup: DateTimeZone::PER_COUNTRY); }
/** @return list<string> */
function listed(): array { return timezone_identifiers_list(DateTimeZone::PER_COUNTRY); }
/** @return list<string> */
function listedFor(string $country): array { return timezone_identifiers_list(DateTimeZone::PER_COUNTRY, $country); }
/** @return list<string> */
function all(): array { return DateTimeZone::listIdentifiers(); }
/** @return list<string> */
function denmark(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, 'DK'); }
/** @return list<string> */
function digits(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, '12'); }
/** @return list<string> */
function otherGroup(?string $country): array { return DateTimeZone::listIdentifiers(DateTimeZone::EUROPE, $country); }
/** @return list<string> */
function combined(): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY | DateTimeZone::EUROPE); }
/** @return list<string> */
function either(bool $all): array { return timezone_identifiers_list($all ? DateTimeZone::ALL : DateTimeZone::PER_COUNTRY, 'DK'); }
/** @param int<0, 2047> $group
 * @return list<string> */
function limited(int $group): array { return timezone_identifiers_list($group); }
/** @return list<string>
 * @throws \ValueError */
function declared(string $country): array { return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, $country); }
/** @return list<string> */
function caught(string $country): array
{
    try {
        return DateTimeZone::listIdentifiers(DateTimeZone::PER_COUNTRY, $country);
    } catch (\ValueError) {
        return [];
    }
}
