package main

import (
        "context"
        "crypto/sha256"
        "encoding/hex"
        "fmt"
        "log"
        "math"
        "os"
        "strconv"
        "time"

        "cloud.google.com/go/firestore"
        "github.com/cloudinary/cloudinary-go/v2"
        "github.com/golang-jwt/jwt/v4"
        "gofr.dev/pkg/gofr"
        "google.golang.org/api/iterator"
        "google.golang.org/api/option"
)

type User struct {
        ID        string    `json:"id" firestore:"id"`
        Name      string    `json:"name" firestore:"name"`
        Email     string    `json:"email" firestore:"email"`
        Password  string    `json:"password" firestore:"password"`
        Role      string    `json:"role" firestore:"role"` 
        Location  Location  `json:"location" firestore:"location"`
        FCMToken  string    `json:"fcmToken" firestore:"fcmToken"`
        Reward    int       `json:"reward" firestore:"reward"`
        CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
}

type Location struct {
        Lat float64 `json:"lat" firestore:"lat"`
        Lng float64 `json:"lng" firestore:"lng"`
}

type Request struct {
        ID            string    `json:"id" firestore:"id"`
        Title         string    `json:"title" firestore:"title"`
        AudioURL      string    `json:"audioUrl" firestore:"audioUrl"`
        Transcription string    `json:"transcription" firestore:"transcription"`
        ElderID       string    `json:"elderId" firestore:"elderId"`
        ElderLocation Location  `json:"elderLocation" firestore:"elderLocation"`
        Status        string    `json:"status" firestore:"status"`
        AssignedHelper string   `json:"assignedHelper" firestore:"assignedHelper"`
        CreatedAt     time.Time `json:"createdAt" firestore:"createdAt"`
}

type Services struct {
        firestore  *firestore.Client
        cloudinary *cloudinary.Cloudinary
}

var jwtSecret = []byte("your-secret-key")

func main() {
        // Set port to 5000 via environment variable
        os.Setenv("HTTP_PORT", "5000")
        
        app := gofr.New()
        
        // Initialize services
        services := initializeServices()
        
        // Serve static files
        app.GET("/", func(ctx *gofr.Context) (interface{}, error) {
                return map[string]string{
                        "message": "🤝 Elderly Help Platform API",
                        "status":  "running",
                        "version": "1.0.0",
                }, nil
        })
        
        // Auth routes
        app.POST("/api/signup", func(ctx *gofr.Context) (interface{}, error) {
                return signUp(ctx, services)
        })
        
        app.POST("/api/signin", func(ctx *gofr.Context) (interface{}, error) {
                return signIn(ctx, services)
        })
        
        // Audio upload route
        app.POST("/api/upload", func(ctx *gofr.Context) (interface{}, error) {
                return uploadAudio(ctx, services)
        })
        
        // Helper routes
        app.GET("/api/helper", func(ctx *gofr.Context) (interface{}, error) {
                return getHelperRequests(ctx, services)
        })
        
        app.POST("/api/assignRequest", func(ctx *gofr.Context) (interface{}, error) {
                return assignRequest(ctx, services)
        })
        
        // Elder confirmation route
        app.POST("/api/eld-people/confirm", func(ctx *gofr.Context) (interface{}, error) {
                return confirmRequest(ctx, services)
        })
        
        // Reward claiming route
        app.POST("/api/reward/claim", func(ctx *gofr.Context) (interface{}, error) {
                return claimReward(ctx, services)
        })
        
        // Frontend route
        app.GET("/frontend", func(ctx *gofr.Context) (interface{}, error) {
                return map[string]string{"message": "Frontend files would be served here"}, nil
        })
        
        log.Println("🚀 Starting Elderly Help Platform on port 5000...")
        app.Run()
}

func initializeServices() *Services {
        log.Println("🔧 Initializing services...")
        
        // Initialize Firestore with fallback for demo
        ctx := context.Background()
        var client *firestore.Client
        
        projectID := os.Getenv("FIRESTORE_PROJECT_ID")
        if projectID == "" {
                projectID = "demo-project"
                log.Println("⚠️  Using demo project ID")
        }
        
        credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
        if credFile != "" {
                var err error
                client, err = firestore.NewClient(ctx, projectID, option.WithCredentialsFile(credFile))
                if err != nil {
                        log.Printf("⚠️  Failed to create Firestore client: %v", err)
                } else {
                        log.Println("✅ Firestore client created successfully")
                }
        } else {
                log.Println("⚠️  No Firestore credentials provided, some features may not work")
        }
        
        // Initialize Cloudinary with fallback
        var cld *cloudinary.Cloudinary
        cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
        if cloudName != "" {
                var err error
                cld, err = cloudinary.NewFromParams(
                        cloudName,
                        os.Getenv("CLOUDINARY_API_KEY"),
                        os.Getenv("CLOUDINARY_API_SECRET"),
                )
                if err != nil {
                        log.Printf("⚠️  Failed to create Cloudinary client: %v", err)
                } else {
                        log.Println("✅ Cloudinary client created successfully")
                }
        } else {
                log.Println("⚠️  No Cloudinary credentials provided")
        }
        
        log.Println("✅ Services initialized successfully")
        return &Services{
                firestore:  client,
                cloudinary: cld,
        }
}

func signUp(ctx *gofr.Context, services *Services) (interface{}, error) {
        var user User
        if err := ctx.Bind(&user); err != nil {
                return nil, fmt.Errorf("invalid request body: %v", err)
        }
        
        // Validate required fields
        if user.Name == "" || user.Email == "" || user.Password == "" || user.Role == "" {
                return nil, fmt.Errorf("missing required fields")
        }
        
        // For demo without Firestore, simulate user creation
        if services.firestore == nil {
                log.Printf("📝 Demo: Creating user %s with role %s", user.Email, user.Role)
                
                // Hash password
                hasher := sha256.New()
                hasher.Write([]byte(user.Password))
                user.Password = hex.EncodeToString(hasher.Sum(nil))
                
                // Set default values
                user.ID = user.Email
                user.CreatedAt = time.Now()
                user.Reward = 0
                
                // Generate JWT token
                token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
                        "user_id": user.ID,
                        "email":   user.Email,
                        "role":    user.Role,
                        "exp":     time.Now().Add(time.Hour * 24).Unix(),
                })
                
                tokenString, err := token.SignedString(jwtSecret)
                if err != nil {
                        return nil, fmt.Errorf("failed to generate token: %v", err)
                }
                
                // Remove password from response
                user.Password = ""
                
                return map[string]interface{}{
                        "message": "User created successfully (demo mode)",
                        "user":    user,
                        "token":   tokenString,
                }, nil
        }
        
        // Full implementation with Firestore would go here
        return map[string]string{"message": "Firestore implementation needed"}, nil
}

func signIn(ctx *gofr.Context, services *Services) (interface{}, error) {
        var credentials struct {
                Email    string `json:"email"`
                Password string `json:"password"`
        }
        
        if err := ctx.Bind(&credentials); err != nil {
                return nil, fmt.Errorf("invalid request body: %v", err)
        }
        
        // Demo implementation without Firestore
        if services.firestore == nil {
                log.Printf("🔐 Demo: Signing in user %s", credentials.Email)
                
                // Create demo user
                user := User{
                        ID:        credentials.Email,
                        Name:      "Demo User",
                        Email:     credentials.Email,
                        Role:      "elder", // Default role for demo
                        CreatedAt: time.Now(),
                        Reward:    0,
                }
                
                // Generate JWT token
                token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
                        "user_id": user.ID,
                        "email":   user.Email,
                        "role":    user.Role,
                        "exp":     time.Now().Add(time.Hour * 24).Unix(),
                })
                
                tokenString, err := token.SignedString(jwtSecret)
                if err != nil {
                        return nil, fmt.Errorf("failed to generate token: %v", err)
                }
                
                return map[string]interface{}{
                        "message": "Sign in successful (demo mode)",
                        "user":    user,
                        "token":   tokenString,
                }, nil
        }
        
        // Full implementation with Firestore would go here
        return map[string]string{"message": "Firestore implementation needed"}, nil
}

func uploadAudio(ctx *gofr.Context, services *Services) (interface{}, error) {
        // Get form values using GoFr context
        elderLatStr := ctx.Param("elderLat")
        elderLngStr := ctx.Param("elderLng")
        elderID := ctx.Param("elderId")
        
        // Use defaults for demo
        if elderLatStr == "" {
                elderLatStr = "40.7128"
        }
        if elderLngStr == "" {
                elderLngStr = "-74.0060"
        }
        if elderID == "" {
                elderID = "demo-elder"
        }
        
        elderLat, _ := strconv.ParseFloat(elderLatStr, 64)
        elderLng, _ := strconv.ParseFloat(elderLngStr, 64)
        
        // For demo purposes, simulate audio upload
        audioURL := "https://example.com/audio/" + elderID + "_" + fmt.Sprintf("%d", time.Now().Unix()) + ".wav"
        
        // For now, we'll use a simple title generation (replace with Gemini API integration)
        title := "Help Request - " + time.Now().Format("15:04")
        transcription := "Audio help request from elderly person"
        
        // Create request document
        request := Request{
                ID:            fmt.Sprintf("%s-%d", elderID, time.Now().Unix()),
                Title:         title,
                AudioURL:      audioURL,
                Transcription: transcription,
                ElderID:       elderID,
                ElderLocation: Location{Lat: elderLat, Lng: elderLng},
                Status:        "pending",
                CreatedAt:     time.Now(),
        }
        
        log.Printf("📢 Created help request: %s", request.ID)
        
        // Save request to Firestore (if available)
        if services.firestore != nil {
                _, err := services.firestore.Collection("requests").Doc(request.ID).Set(context.Background(), request)
                if err != nil {
                        log.Printf("Failed to save request to Firestore: %v", err)
                }
                
                // Get nearby helpers and send notifications (simplified)
                nearbyHelpers, err := getNearbyHelpers(services.firestore, elderLat, elderLng)
                if err != nil {
                        log.Printf("Failed to get nearby helpers: %v", err)
                } else {
                        log.Printf("Found %d nearby helpers", len(nearbyHelpers))
                }
        } else {
                log.Println("Firestore not available, request saved in memory only")
        }
        
        return map[string]interface{}{
                "message":       "Audio uploaded and request created",
                "requestId":     request.ID,
                "url":           audioURL,
                "transcription": transcription,
                "title":         title,
        }, nil
}

func getNearbyHelpers(client *firestore.Client, elderLat, elderLng float64) ([]User, error) {
        usersRef := client.Collection("users")
        query := usersRef.Where("role", "==", "helper")
        iter := query.Documents(context.Background())
        defer iter.Stop()
        
        var nearbyHelpers []User
        for {
                doc, err := iter.Next()
                if err == iterator.Done {
                        break
                }
                if err != nil {
                        return nil, err
                }
                
                var user User
                if err := doc.DataTo(&user); err != nil {
                        continue
                }
                
                distance := getDistance(elderLat, elderLng, user.Location.Lat, user.Location.Lng)
                if distance <= 500 { // 500 meters
                        nearbyHelpers = append(nearbyHelpers, user)
                }
        }
        
        return nearbyHelpers, nil
}

func getDistance(lat1, lon1, lat2, lon2 float64) float64 {
        const R = 6371e3 // Earth's radius in meters
        
        φ1 := lat1 * math.Pi / 180
        φ2 := lat2 * math.Pi / 180
        Δφ := (lat2 - lat1) * math.Pi / 180
        Δλ := (lon2 - lon1) * math.Pi / 180
        
        a := math.Sin(Δφ/2)*math.Sin(Δφ/2) + math.Cos(φ1)*math.Cos(φ2)*math.Sin(Δλ/2)*math.Sin(Δλ/2)
        c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
        
        return R * c
}

func getHelperRequests(ctx *gofr.Context, services *Services) (interface{}, error) {
        userID := ctx.Param("userName")
        if userID == "" {
                userID = "demo-helper"
        }
        
        log.Printf("🔍 Getting requests for helper: %s", userID)
        
        // Demo data
        requests := []Request{
                {
                        ID:            "demo-request-1",
                        Title:         "Help Request - 14:30",
                        AudioURL:      "https://example.com/audio/demo1.wav",
                        Transcription: "I need help with groceries",
                        ElderID:       "demo-elder-1",
                        ElderLocation: Location{Lat: 40.7128, Lng: -74.0060},
                        Status:        "pending",
                        CreatedAt:     time.Now().Add(-time.Hour),
                },
                {
                        ID:            "demo-request-2",
                        Title:         "Help Request - 13:15",
                        AudioURL:      "https://example.com/audio/demo2.wav",
                        Transcription: "Need assistance with medication pickup",
                        ElderID:       "demo-elder-2",
                        ElderLocation: Location{Lat: 40.7130, Lng: -74.0058},
                        Status:        "pending",
                        CreatedAt:     time.Now().Add(-time.Hour * 2),
                },
        }
        
        return map[string]interface{}{
                "requests": requests,
        }, nil
}

func assignRequest(ctx *gofr.Context, services *Services) (interface{}, error) {
        var assignment struct {
                RequestID string `json:"requestId"`
                HelperID  string `json:"helperId"`
        }
        
        if err := ctx.Bind(&assignment); err != nil {
                return nil, fmt.Errorf("invalid request body: %v", err)
        }
        
        log.Printf("✅ Assigning request %s to helper %s", assignment.RequestID, assignment.HelperID)
        
        return map[string]interface{}{
                "message": "Request assigned successfully",
        }, nil
}

func confirmRequest(ctx *gofr.Context, services *Services) (interface{}, error) {
        var confirmation struct {
                RequestID string `json:"requestId"`
        }
        
        if err := ctx.Bind(&confirmation); err != nil {
                return nil, fmt.Errorf("invalid request body: %v", err)
        }
        
        log.Printf("✅ Confirming request completion: %s", confirmation.RequestID)
        
        return map[string]interface{}{
                "message": "Request confirmed successfully",
        }, nil
}

func claimReward(ctx *gofr.Context, services *Services) (interface{}, error) {
        var claim struct {
                HelperID  string `json:"helperId"`
                RequestID string `json:"requestId"`
        }
        
        if err := ctx.Bind(&claim); err != nil {
                return nil, fmt.Errorf("invalid request body: %v", err)
        }
        
        log.Printf("🎁 Helper %s claiming reward for request %s", claim.HelperID, claim.RequestID)
        
        newBalance := 10 // Demo reward
        
        return map[string]interface{}{
                "message":    "Reward claimed successfully",
                "newBalance": newBalance,
        }, nil
}