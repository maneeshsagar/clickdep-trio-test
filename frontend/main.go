package main
import ("log";"net/http";"os")
func main() {
	port := os.Getenv("PORT"); if port == "" { port = "3000" }
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("frontend ok")) })
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
