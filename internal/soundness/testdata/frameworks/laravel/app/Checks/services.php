<?php

namespace App\Checks;

use App\Models\Author;
use App\Services\Clock;
use App\Services\FixedClock;
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Http\Request;
use Illuminate\Support\Arr;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\App;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Validator;
use Illuminate\Support\Str;

function container(): void
{
    $app = app();
    $clock = app(Clock::class);
    $named = app('clock');
    $made = app()->make(Clock::class);
    $resolved = resolve(FixedClock::class);
    $facade = App::make(Clock::class);
    $cache = app('cache');
    $store = app('cache.store');
    $repository = app(Repository::class);
    $config = app('config');
    $db = app('db');
    $bound = app()->bound('clock');
    $request = app('request');
}

function facades(): void
{
    $put = Cache::put('key', 5);
    $got = Cache::get('key');
    $absent = Cache::get('absent');
    $has = Cache::has('key');
    $remembered = Cache::remember('text', 60, fn (): string => 'text');
    $forever = Cache::rememberForever('number', fn (): int => 3);
    $pulled = Cache::pull('key');
    $hash = Hash::make('secret');
    $checked = Hash::check('secret', $hash);
    $rows = DB::select('select * from authors');
    $row = DB::table('authors')->first();
    $table = DB::table('authors')->where('id', 1)->get();
    $names = DB::table('authors')->pluck('name');
    $affected = DB::update('update authors set active = 1 where id = 99');
    $transaction = DB::transaction(fn (): int => 7);
    $connection = DB::connection();
}

function helpers(): void
{
    $debug = config('app.debug');
    $missing = config('app.missing');
    $fallback = config('app.missing', 5);
    $all = config();
    $string = Config::string('app.name');
    $name = env('PHPKIT_MISSING');
    $defaulted = env('PHPKIT_MISSING', 'text');
    $now = now();
    $today = today();
    $base = base_path('app');
    $storage = storage_path();
    $collected = collect([1, 2, 3]);
    $value = value(fn (): int => 3);
    $tapped = tap(new FixedClock(), function (FixedClock $clock): void {
        $inner = $clock;
    });
    $with = with(5, fn (int $number): string => (string) $number);
    $optional = optional(null)->name;
    $class = class_basename(FixedClock::class);
    $retried = retry(2, fn (): string => 'done');
    $rescued = rescue(fn (): int => 1, 'failed');
    $translated = __('auth.failed');
    $untranslated = trans('messages.absent');
    $blank = blank('');
    $filled = filled('a');
    $encrypted = encrypt('text');
    $decrypted = decrypt($encrypted);
    $hashed = bcrypt('text');
    $data = data_get(['a' => ['b' => 1]], 'a.b');
    $url = url('path');
    $session = session('key');
    $request = request();
    $input = request('key');
    $validated = validator(['a' => 1], ['a' => 'integer']);
    $response = response('text');
    $json = response()->json(['a' => 1]);
    $redirect = redirect('path');
    $fluent = str('text');
    $string = str('text')->upper()->toString();
}

/** @param list<int> $given */
function collections(array $given): void
{
    $numbers = collect($given);
    $mapped = $numbers->map(fn (int $number): string => (string) $number);
    $filtered = $numbers->filter(fn (int $number): bool => $number > 1);
    $first = $numbers->first();
    $found = $numbers->first(fn (int $number): bool => $number > 5);
    $last = $numbers->last();
    $sum = $numbers->sum();
    $average = $numbers->avg();
    $max = $numbers->max();
    $sorted = $numbers->sort()->values();
    $array = $numbers->all();
    $chunks = $numbers->chunk(2);
    $grouped = $numbers->groupBy(fn (int $number): string => $number > 1 ? 'big' : 'small');
    $keyed = $numbers->keyBy(fn (int $number): string => "n$number");
    $reduced = $numbers->reduce(fn (int $carry, int $number): int => $carry + $number, 0);
    [$large, $small] = $numbers->partition(fn (int $number): bool => $number > 1);
    $joined = $numbers->implode(',');
    $contains = $numbers->contains(3);
    $popped = $numbers->pop();
    $shifted = $numbers->shift();
    $empty = $numbers->isEmpty();
    $flat = collect([[1], [2, 3]])->flatten();
    $collapsed = collect([[1], [2, 3]])->collapse();
    $merged = collect(['a' => 1])->merge(['b' => 2]);
    $plucked = collect([['id' => 1, 'name' => 'a']])->pluck('name', 'id');
    $zipped = collect([1, 2])->zip([3, 4]);
    $searched = collect(['a', 'b'])->search('b');
    $lazy = collect([1, 2])->lazy()->map(fn (int $number): int => $number * 2)->all();
    $each = collect([1, 2])->each(function (int $number): void {
        $seen = $number;
    });
    $combined = collect(['a', 'b'])->combine([1, 2]);
    $flipped = collect(['a' => 'b'])->flip();
    $got = collect(['a' => 1])->get('z');
    $unique = collect([1, 1, 2])->unique();
    $higher = Author::all()->map->name;
}

function strings(): void
{
    $slug = Str::slug('Some Text');
    $random = Str::random(8);
    $snake = Str::snake('SomeText');
    $after = Str::after('a.b', '.');
    $contains = Str::contains('abc', ['a', 'z']);
    $limit = Str::limit('some long text', 5);
    $uuid = Str::uuid();
    $of = Str::of('text');
    $length = Str::of('text')->length();
    $explode = Str::of('a,b')->explode(',');
    $matched = Str::of('a1')->match('/\d/');
    $get = Arr::get(['a' => ['b' => 1]], 'a.b');
    $first = Arr::first(explode(',', Str::lower('1,2')), fn (string $number): bool => $number === '5');
    $only = Arr::only(['a' => 1, 'b' => 2], ['a']);
    $wrapped = Arr::wrap('a');
    $dotted = Arr::dot(['a' => ['b' => 1]]);
}

function requests(): void
{
    $request = Request::create('/path?a=1&b[]=2', 'POST', ['c' => '3']);
    $all = $request->all();
    $input = $request->input('a');
    $none = $request->input('z');
    $fallback = $request->input('z', 'default');
    $query = $request->query('a');
    $list = $request->query('b');
    $integer = $request->integer('a');
    $boolean = $request->boolean('a');
    $text = $request->string('a');
    $date = $request->date('z');
    $has = $request->has('a');
    $method = $request->method();
    $path = $request->path();
    $header = $request->header('Host');
    $absent = $request->header('X-Absent');
    $user = $request->user();
    $route = $request->route();
    $ip = $request->ip();
    $only = $request->only(['a']);
    $file = $request->file('z');
    $token = $request->bearerToken();
    $validator = Validator::make($request->all(), ['a' => 'required|integer']);
    $fails = $validator->fails();
    $validated = $validator->validated();
}
