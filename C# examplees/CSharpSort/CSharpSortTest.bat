@echo off
setlocal enabledelayedexpansion

set COUNTER=0
set MAX=7

echo Building the C# project...
dotnet build -c Release -o ./build
if errorlevel 1 (
    echo Build failed.
    exit /b 1
)

echo > result2.txt

echo Cold Running tests...
dotnet ./build/CSharpSort.dll randomIntegers.in 16 > NUL

echo Running tests for no multithreading...
echo C# >> result2.txt
echo ### No Multithreading >> result2.txt
:NoThreadLoop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 0 >> result2.txt
    goto NoThreadLoop
)

set COUNTER=0
echo Running tests for 1 thread...
echo ### Threading with 1 thread >> result2.txt
:Thread1Loop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 1 >> result2.txt
    goto Thread1Loop
)

set COUNTER=0
echo Running tests for 2 threads...
echo ### Multithreading with 2 threads >> result2.txt
:Thread2Loop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 2 >> result2.txt
    goto Thread2Loop
)

set COUNTER=0
echo Running tests for 4 threads...
echo ### Multithreading with 4 threads >> result2.txt
:Thread4Loop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 4 >> result2.txt
    goto Thread4Loop
)

set COUNTER=0
echo Running tests for 8 threads...
echo ### Multithreading with 8 threads >> result2.txt
:Thread8Loop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 8 >> result2.txt
    goto Thread8Loop
)

set COUNTER=0
echo Running tests for 16 threads...
echo ### Multithreading with 16 threads >> result2.txt
:Thread16Loop
if %COUNTER% lss %MAX% (
    set /a COUNTER+=1
    echo Running test #%COUNTER%
    dotnet ./build/CSharpSort.dll randomIntegers.in 16 >> result2.txt
    goto Thread16Loop
)

echo Done
