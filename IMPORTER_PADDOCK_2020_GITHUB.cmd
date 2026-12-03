@echo off
setlocal EnableExtensions DisableDelayedExpansion
cd /d "%~dp0"
title Import PADDOCK 2020 V4.26 - GitHub
set "REPO=https://github.com/virtualcenterexperience/PADDOCK_2020.git"
echo.
echo === Import du jeu vers le depot prive PADDOCK_2020 ===
echo Dossier : %CD%
if not exist "index.html" goto wrongfolder
if not exist "scripts\main.js" goto wrongfolder
if not exist "payload\" goto wrongfolder
if not exist "LANCER_PADDOCK_2020.exe" goto wrongfolder
findstr /c:"4.26" index.html >nul || (echo ATTENTION : version 4.26 non detectee. Applique les patchs avant import. & goto failure)
set "GITEXE="
for /f "delims=" %%G in ('where git.exe 2^>nul') do if not defined GITEXE set "GITEXE=%%G"
if not defined GITEXE if exist "%ProgramFiles%\Git\cmd\git.exe" set "GITEXE=%ProgramFiles%\Git\cmd\git.exe"
if not defined GITEXE for /f "delims=" %%G in ('dir /b /ad /o-n "%LOCALAPPDATA%\GitHubDesktop\app-*" 2^>nul') do if not defined GITEXE if exist "%LOCALAPPDATA%\GitHubDesktop\%%G\resources\app\git\cmd\git.exe" set "GITEXE=%LOCALAPPDATA%\GitHubDesktop\%%G\resources\app\git\cmd\git.exe"
if not defined GITEXE (echo Git introuvable. Installe Git for Windows : https://git-scm.com/download/win & goto failure)
"%GITEXE%" --version || goto failure
echo.
echo Connexion GitHub. Connecte-toi si le navigateur te le demande.
set "CHECK=%TEMP%\paddock-check-%RANDOM%-%RANDOM%.txt"
"%GITEXE%" ls-remote --heads --tags "%REPO%" > "%CHECK%"
if errorlevel 1 (del "%CHECK%" 2>nul & goto failure)
for %%F in ("%CHECK%") do if %%~zF GTR 0 (del "%CHECK%" & echo Le depot contient deja des commits. Aucun ecrasement effectue. & goto failure)
del "%CHECK%"
if exist .git goto existing
"%GITEXE%" init -b main || goto failure
"%GITEXE%" remote add origin "%REPO%" || goto failure
goto configured
:existing
"%GITEXE%" remote get-url origin | findstr /x /i /c:"%REPO%" >nul || (echo Depot local different : import annule. & goto failure)
"%GITEXE%" symbolic-ref --short HEAD | findstr /x /c:"main" >nul || (echo Branche locale differente de main. Import annule. & goto failure)
:configured
if not exist .gitignore (
  >.gitignore echo # Fichiers locaux uniquement
)
>>.git/info/exclude echo /IMPORTER_PADDOCK_2020_GITHUB.cmd
>>.git/info/exclude echo /ui426-test.html
>>.git/info/exclude echo .env
>>.git/info/exclude echo .env.*
>>.git/info/exclude echo *.pem
>>.git/info/exclude echo *.key
>>.git/info/exclude echo *.log
>>.git/info/exclude echo __pycache__/
>>.git/info/exclude echo node_modules/
>>.git/info/exclude echo Thumbs.db
>>.git/info/exclude echo .DS_Store
"%GITEXE%" config user.name >nul 2>nul || "%GITEXE%" config user.name "Virtual Center Experience"
"%GITEXE%" config user.email >nul 2>nul
if errorlevel 1 (
  echo Configure ton adresse de commit GitHub, ou ton adresse noreply.
  set /p "MAIL=Adresse : "
  call :setmail
  if errorlevel 1 goto failure
)
echo.
echo Preparation de tous les dossiers du jeu...
"%GITEXE%" add -A || goto failure
"%GITEXE%" diff --cached --stat
echo.
echo Verifie la liste ci-dessus : aucun secret ni fichier personnel ne doit etre inclus.
choice /c ON /n /m "Confirmer l'envoi vers le depot prive ? [O/N] "
if errorlevel 2 goto failure
"%GITEXE%" diff --cached --quiet
if errorlevel 1 ("%GITEXE%" commit -m "Import initial PADDOCK 2020 V4.26" || goto failure)
"%GITEXE%" push -u origin main || goto failure
"%GITEXE%" ls-remote --heads origin main || goto failure
echo.
echo IMPORT TERMINE. Tous les fichiers suivis ont ete envoyes.
start "" "https://github.com/virtualcenterexperience/PADDOCK_2020"
pause
exit /b 0
:setmail
if not defined MAIL exit /b 1
"%GITEXE%" config user.email "%MAIL%"
exit /b %errorlevel%
:wrongfolder
echo Place ce fichier CMD dans le dossier complet du jeu, a cote de index.html et de LANCER_PADDOCK_2020.exe.
:failure
echo.
echo Import non termine. Aucun push force ne sera effectue.
pause
exit /b 1
