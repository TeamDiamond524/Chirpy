package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/TeamDiamond524/Chirpy/internal/auth"
	"github.com/TeamDiamond524/Chirpy/internal/database"
	"github.com/google/uuid"
)

func ReadinessHandler(res http.ResponseWriter, req *http.Request) {
    //Set header type
    res.Header().Set("Content-Type", "text/plain; charset=utf-8")

    //Set custom status code
    res.WriteHeader(200)

    //Write body
    res.Write([]byte("OK"))
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        a.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}
func (a *apiConfig) MetricsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.WriteHeader(200)
    w.Write(fmt.Appendf([]byte{}, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, a.fileserverHits.Load()))
}

func (a *apiConfig) ResetHandler(w http.ResponseWriter, r *http.Request) {
    if a.platform != "dev" {
        w.WriteHeader(403)
        return
    }

    a.fileserverHits.Store(0)
    a.dbQueires.ResetUsers(context.Background())
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(200)
}

func (a *apiConfig) GetChirpHandler(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")
	fmt.Printf("%v", chirpID)
	
	chirpUUID, err := uuid.Parse(chirpID)
	if err != nil {
		fmt.Printf("Error while parsing UUID: %v\n", err)
		return
	}

	chirp, err := a.dbQueires.GetChirp(context.Background(), chirpUUID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			RespondWithError(w, 404, "No chirp in database with that UUID")
			return
		}

		w.WriteHeader(400)
		fmt.Printf("Error while getting chirp data: %v\n", err)
		return
	}

	RespondWithJSON(w, 200, chirp)
}

func (a *apiConfig) CreateChirpHandler(w http.ResponseWriter, r *http.Request) {
    decoder := json.NewDecoder(r.Body)

    clientInput := database.CreateChirpParams{}
    if err := decoder.Decode(&clientInput); err != nil {
        fmt.Printf("Error decoding parameters: %v\n", err)
        RespondWithError(w, 400, "Something went wrong")
        return
    }

    if len(clientInput.Body) > 140 {
        RespondWithError(w, 400, "Chirp is too long")
        return
    }

    chirp, err := a.dbQueires.CreateChirp(context.Background(), clientInput)
    if err != nil {
        fmt.Printf("Error while creating new chirp: %s\n", err)
        RespondWithError(w, 400, "Something went wrong")
        return
    }

    RespondWithJSON(w, 201, chirp)
}

func (a *apiConfig) GetAllChirpsHandler(w http.ResponseWriter, r *http.Request) {
	chirps, err := a.dbQueires.GetAllChirps(context.Background())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			RespondWithError(w, 404, "No chirps in database.")
			fmt.Printf("No chirps in database.")
			return
		}

		w.WriteHeader(404)
		fmt.Printf("Error with query: %v\n", err)
		return
	}
	RespondWithJSON(w, 200, chirps)
}

func RespondWithError(w http.ResponseWriter, code int, errMsg string) {
    type errorParameters struct {
        Error string `json:"error"`
    }

    w.WriteHeader(code)

    resError := errorParameters{
        Error: errMsg,
    }

    resData, err := json.Marshal(resError)
    if err != nil {
        fmt.Printf("Error marshalling JSON: %s\n", err)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.Write(resData)
}

func RespondWithJSON(w http.ResponseWriter, code int, payload any) {
    resData, err := json.Marshal(payload)
    if err != nil {
        fmt.Printf("Error marshalling JSON: %s\n", err)
        w.WriteHeader(400)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    w.Write(resData)
}

func CleanBody(body string) string {
    banned_words := []string{"kerfuffle", "sharbert", "fornax"}
    words := strings.Split(body, " ")

    for i, word := range words {
        if slices.Contains(banned_words, strings.ToLower(word)) {
            words[i] = "****"
        }
    }
    
    return strings.Join(words, " ")
}

func (a *apiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
    type userParam struct {
		Password string `json:"password"`
        Email	 string `json:"email"`
    }

    var ReqData userParam
    decoder := json.NewDecoder(r.Body)

    if err := decoder.Decode(&ReqData); err != nil {
        fmt.Printf("Error while decoding json: %s\n", err)
        w.WriteHeader(400)
        return
    }

	var createUserData database.CreateUserParams
	var err error

	if len(ReqData.Password) == 0 {
		RespondWithError(w, 404, "Empty password")
		return
	}

	createUserData.Email = ReqData.Email
	createUserData.HashedPassword, err = auth.HashPassword(ReqData.Password)

	if err != nil {
		fmt.Printf("Error while hashing password: %v\n", err)
		w.WriteHeader(404)
		return
	}

    user, err := a.dbQueires.CreateUser(context.Background(), createUserData)
    if err != nil {
        fmt.Printf("Errorn while creating user: %s\n", err)
        w.WriteHeader(400)
        return
    }

    userData, err := json.Marshal(user)
    if err != nil {
        fmt.Printf("Error while marshaling data: %s\n", err)
        w.WriteHeader(400)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(201)
    w.Write(userData)
}

func (a *apiConfig) LoginHandler(w http.ResponseWriter, r *http.Request) {
    type userParam struct {
		Password string `json:"password"`
        Email	 string `json:"email"`
    }

    var ReqData userParam
    decoder := json.NewDecoder(r.Body)

    if err := decoder.Decode(&ReqData); err != nil {
        fmt.Printf("Error while decoding json: %s\n", err)
        w.WriteHeader(400)
        return
    }


	user, err := a.dbQueires.GetUser(context.Background(), ReqData.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			RespondWithError(w, 404, "There is no user with that email")
			return
		}
		fmt.Printf("Error while getting user data: %v\n", err)
		return
	}

	matchingPwd, err := auth.CheckPasswordHash(ReqData.Password, user.HashedPassword)
	if err != nil {
		fmt.Printf("Error with checking hashed password: %v", err)
		return
	}

	if !matchingPwd {
		RespondWithError(w, 401, "Incorrect email or password")
		return
	}

	RespondWithJSON(w, 200, user)
}
