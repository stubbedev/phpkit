@extends('layout')

@section('content')
    @if ($user && $user->admin)
        <h1>{{ $title ?? 'Untitled' }}</h1>
    @elseif ($guest)
        <p>{{ $guest->name ?: 'nobody' }}</p>
    @else
        <p>Nothing</p>
    @endif

    @foreach ($items as $item)
        <li @class(['on' => $item->on])>{!! $item?->label !!}</li>
    @endforeach

    @forelse ($rows as $row)
        {{ $row }}
    @empty
        none
    @endforelse

    @while ($left > 0)
        @php($left--)
    @endwhile

    @switch($kind)
        @case(1)
            one
            @break
        @default
            many
    @endswitch

    @php
        $names = array_map(fn ($one) => $one?->name, $items);
    @endphp

    @isset($first, $second)
        both
    @endisset
@endsection
