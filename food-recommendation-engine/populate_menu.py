import requests
import json

# Define a list of dictionaries for the menu items
MENU_ITEMS = [
    # Appetizers
    {"name": "Spring Rolls", "description": "Crispy fried rolls with vegetables and pork.", "price": 6.99, "is_available": True, "category": "Appetizer"},
    {"name": "Garlic Bread", "description": "Toasted bread with garlic butter and herbs.", "price": 4.50, "is_available": True, "category": "Appetizer"},
    {"name": "Bruschetta", "description": "Toasted bread with tomatoes, garlic, and basil.", "price": 7.50, "is_available": True, "category": "Appetizer"},

    # Main Courses
    {"name": "Steak Frites", "description": "Grilled steak served with french fries.", "price": 24.99, "is_available": True, "category": "Meat"},
    {"name": "Roast Chicken", "description": "Oven-roasted chicken with seasonal vegetables.", "price": 18.99, "is_available": True, "category": "Meat"},
    {"name": "Pork Ribs", "description": "Slow-cooked pork ribs with BBQ sauce.", "price": 21.50, "is_available": True, "category": "Meat"},
    {"name": "Grilled Salmon", "description": "Freshly grilled salmon served with a side of asparagus and lemon.", "price": 22.75, "is_available": True, "category": "Seafood"},
    {"name": "Fish and Chips", "description": "Battered and fried cod with thick-cut fries.", "price": 16.50, "is_available": True, "category": "Seafood"},
    {"name": "Shrimp Scampi", "description": "Shrimp sauteed in garlic butter and white wine, served over pasta.", "price": 20.00, "is_available": True, "category": "Seafood"},
    {"name": "Quinoa Salad", "description": "A healthy and refreshing salad with quinoa, mixed vegetables, and a light vinaigrette.", "price": 12.50, "is_available": True, "category": "Vegetarian"},
    {"name": "Mushroom Risotto", "description": "Creamy risotto with wild mushrooms and parmesan cheese.", "price": 17.00, "is_available": True, "category": "Vegetarian"},
    {"name": "Vegetable Lasagna", "description": "Layers of pasta with vegetables, ricotta, and marinara sauce.", "price": 16.00, "is_available": True, "category": "Vegetarian"},
    
    # Desserts
    {"name": "New York Cheesecake", "description": "A rich and creamy cheesecake with a graham cracker crust, topped with fresh berries.", "price": 8.99, "is_available": True, "category": "Dessert"},
    {"name": "Chocolate Lava Cake", "description": "Warm chocolate cake with a gooey molten center.", "price": 9.50, "is_available": True, "category": "Dessert"},
    {"name": "Tiramisu", "description": "Classic Italian dessert with layers of coffee-soaked ladyfingers and mascarpone cream.", "price": 9.00, "is_available": True, "category": "Dessert"},

    # Beverages
    {"name": "Iced Matcha Latte", "description": "A cool and refreshing green tea latte with milk and a hint of sweetness.", "price": 5.50, "is_available": True, "category": "Beverage"},
    {"name": "Mango Lassi", "description": "A creamy and sweet yogurt-based drink with mango pulp.", "price": 4.75, "is_available": True, "category": "Beverage"},
    {"name": "Espresso", "description": "A strong, concentrated coffee shot.", "price": 3.00, "is_available": True, "category": "Beverage"}
]

# The API endpoint
URL = "http://localhost:8080/api/v1/menu-items"

# Loop through the list and send a POST request for each item
for item in MENU_ITEMS:
    try:
        response = requests.post(URL, headers={"Content-Type": "application/json"}, data=json.dumps(item))
        response.raise_for_status()  # Raise an exception for bad status codes
        print(f"Successfully added '{item['name']}'. Status code: {response.status_code}")
    except requests.exceptions.RequestException as e:
        print(f"Error adding '{item['name']}': {e}")
