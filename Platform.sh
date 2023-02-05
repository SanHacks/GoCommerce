#Run command 'platform ssh' to open an SSH connection to your application.

if [ -z "$PLATFORM_BRANCH" ]; then
    echo "This script is only meant to be run on Platform.sh."
    exit 1
fi

# Get the environment variables from Platform.sh.
PLATFORM_ROUTES=$(platform routes --pipe)
PLATFORM_VARIABLES=$(platform variables --pipe)

# Set the database credentials.

# The database credentials are stored in the 'database' relationship.

# The relationship is always named 'database', but the actual name of the

# service in the .platform.app.yaml file can be anything.

DATABASE_URL=$(echo "$PLATFORM_VARIABLES" | grep '^database:' | cut -d: -f2-)

# Set the application environment.

# The application environment is stored in the 'env:APP_ENV' variable.

APP_ENV=$(echo "$PLATFORM_VARIABLES" | grep '^env:APP_ENV:' | cut -d: -f3-)

# Set the application debug mode.

# The application debug mode is stored in the 'env:APP_DEBUG' variable.

APP_DEBUG=$(echo "$PLATFORM_VARIABLES" | grep '^env:APP_DEBUG:' | cut -d: -f3-)

# Set the application secret.

APP_ENV=$(echo "$PLATFORM_VARIABLES" | grep '^application:' | cut -d: -f3-)

# Set the application debug mode.

# The application debug mode is stored in the 'env:APP_DEBUG' variable.
