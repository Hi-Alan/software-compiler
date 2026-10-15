<?php

use App\Http\Controllers\Api\AuthController;
use Illuminate\Support\Facades\Route;

// Auth (laravel-cap): Sanctum token endpoints. These stay stable across
// compiles — scc_api.php below is regenerated on every compile.
Route::post('auth/login', [AuthController::class, 'login']);
Route::middleware('auth:sanctum')->group(function (): void {
    Route::post('auth/logout', [AuthController::class, 'logout']);
    Route::get('auth/me', [AuthController::class, 'me']);
});

// Hand-owned entry: add custom routes here.
// IR-generated routes live in scc_api.php (overwritten on compile).
require __DIR__.'/scc_api.php';
