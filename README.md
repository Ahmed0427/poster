### poster

This is a small Go program that fetches movie details from the [OMDb API](http://www.omdbapi.com/) and downloads the movie poster as an image file.

### Installation
Clone the repository and install dependencies:

```bash
git clone https://github.com/your-username/movie-poster-downloader.git
cd movie-poster-downloader
go mod tidy
```

###  Setup
1. Get a free API key from [OMDb API](http://www.omdbapi.com/apikey.aspx).
2. Create a `.env` file in the project root:
    
```env
API_KEY=your_api_key_here
```
    
### Error Handling
- Missing API key → program exits with error.
- Invalid or not found movie → prints OMDb error message.
- Unsupported poster format → program warns and exits.
- Network/HTTP errors → clear error messages are shown.
    
### Example

```bash
go run main.go --title="the matrix" --year=1999
```

This will create a file:

```console
the-matrix.jpg
```

###  Requirements

- Go 1.18+
- OMDb API key
